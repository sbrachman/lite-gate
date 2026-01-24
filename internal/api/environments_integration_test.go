package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/litegate/lite-gate/internal/config"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnvironmentsIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// Setup Helper
	register := func(name, email string) string {
		body, _ := json.Marshal(map[string]string{"email": email, "password": "Password123!", "name": name})
		resp, err := http.Post(server.URL+"/auth/register", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		var authResp struct {
			Token string `json:"token"`
		}
		json.NewDecoder(resp.Body).Decode(&authResp)
		return authResp.Token
	}
	token := register("Env Admin", "envadmin@litegate.io")

	// Get First Project & Staging Env
	reqProjects, _ := http.NewRequest("GET", server.URL+"/api/v1/projects", nil)
	reqProjects.Header.Set("Authorization", "Bearer "+token)
	respProjects, _ := http.DefaultClient.Do(reqProjects)
	var projects []domain.Project
	json.NewDecoder(respProjects.Body).Decode(&projects)

	// Create project if none (though Auth creates Org, it doesn't create Project by default in some flows, but usually empty. Actually TestAuthIntegration verified Org only. TestProjectsIntegration creates Project. Here we need to create one.)
	if len(projects) == 0 {
		// Need Org ID
		reqOrg, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		reqOrg.Header.Set("Authorization", "Bearer "+token)
		respOrg, _ := http.DefaultClient.Do(reqOrg)
		var orgs []domain.Organization
		json.NewDecoder(respOrg.Body).Decode(&orgs)

		bodyProj, _ := json.Marshal(map[string]interface{}{"name": "Env Proj", "key": "env-proj", "organizationId": orgs[0].ID})
		reqCreate, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(bodyProj))
		reqCreate.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(reqCreate)

		// Refresh list
		reqProjects, _ = http.NewRequest("GET", server.URL+"/api/v1/projects", nil)
		reqProjects.Header.Set("Authorization", "Bearer "+token)
		respProjects, _ = http.DefaultClient.Do(reqProjects)
		json.NewDecoder(respProjects.Body).Decode(&projects)
	}
	projectID := projects[0].ID

	reqEnvs, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+projectID.String()+"/environments", nil)
	reqEnvs.Header.Set("Authorization", "Bearer "+token)
	respEnvs, _ := http.DefaultClient.Do(reqEnvs)
	var envs []domain.Environment
	json.NewDecoder(respEnvs.Body).Decode(&envs)
	var stagingEnv domain.Environment
	for _, e := range envs {
		if e.Key == "staging" {
			stagingEnv = e
		}
	}
	assert.NotEmpty(t, stagingEnv.SDKKey)

	t.Run("SDK Key Rotation and Access", func(t *testing.T) {
		// First rotate to get a raw key we can use
		reqInitRotate, _ := http.NewRequest("POST", server.URL+"/api/v1/environments/"+stagingEnv.ID.String()+"/rotate-key", nil)
		reqInitRotate.Header.Set("Authorization", "Bearer "+token)
		respInitRotate, _ := http.DefaultClient.Do(reqInitRotate)
		var initEnv domain.Environment
		json.NewDecoder(respInitRotate.Body).Decode(&initEnv)
		currentRawKey := initEnv.RawSDKKey

		// 1. Verify Access with Current Key
		req, _ := http.NewRequest("GET", server.URL+"/sdk/v1/definitions", nil)
		req.Header.Set("X-SDK-Key", currentRawKey)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// 2. Rotate Key again
		reqRotate, _ := http.NewRequest("POST", server.URL+"/api/v1/environments/"+stagingEnv.ID.String()+"/rotate-key", nil)
		reqRotate.Header.Set("Authorization", "Bearer "+token)
		respRotate, err := http.DefaultClient.Do(reqRotate)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, respRotate.StatusCode)

		var newEnv domain.Environment
		json.NewDecoder(respRotate.Body).Decode(&newEnv)
		assert.NotEqual(t, currentRawKey, newEnv.RawSDKKey)

		// 3. Verify OLD Key is Invalid
		reqOld, _ := http.NewRequest("GET", server.URL+"/sdk/v1/definitions", nil)
		reqOld.Header.Set("X-SDK-Key", currentRawKey)
		respOld, _ := http.DefaultClient.Do(reqOld)
		assert.Equal(t, http.StatusUnauthorized, respOld.StatusCode)

		// 4. Verify NEW Key is Valid
		reqNew, _ := http.NewRequest("GET", server.URL+"/sdk/v1/definitions", nil)
		reqNew.Header.Set("X-SDK-Key", newEnv.RawSDKKey)
		respNew, _ := http.DefaultClient.Do(reqNew)
		assert.Equal(t, http.StatusOK, respNew.StatusCode)
	})
}
