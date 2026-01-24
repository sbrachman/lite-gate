package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/config"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectsIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// Helper to login/register and get token
	register := func(name, email string) string {
		body := map[string]string{
			"email":    email,
			"password": "Password123!",
			"name":     name,
		}
		jsonBody, _ := json.Marshal(body)
		resp, err := http.Post(server.URL+"/auth/register", "application/json", bytes.NewReader(jsonBody))
		require.NoError(t, err)
		defer resp.Body.Close()

		var authResp struct {
			Token string `json:"token"`
		}
		json.NewDecoder(resp.Body).Decode(&authResp)
		return authResp.Token
	}

	token1 := register("User 1", "user1@example.com")
	token2 := register("User 2", "user2@example.com")

	// Get Organization IDs
	getOrg := func(token string) domain.Organization {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		var orgs []domain.Organization
		json.NewDecoder(resp.Body).Decode(&orgs)
		return orgs[0]
	}

	org1 := getOrg(token1)
	org2 := getOrg(token2)

	t.Run("Create Project & Multi-tenancy", func(t *testing.T) {
		projectKey := "demo-app"

		// 1. User 1 Creates Project "Demo App"
		body1 := map[string]interface{}{
			"name":           "Demo App",
			"key":            projectKey,
			"organizationId": org1.ID,
		}
		jsonBody1, _ := json.Marshal(body1)
		req1, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(jsonBody1))
		req1.Header.Set("Authorization", "Bearer "+token1)
		req1.Header.Set("Content-Type", "application/json")
		resp1, err := http.DefaultClient.Do(req1)
		require.NoError(t, err)
		defer resp1.Body.Close()
		assert.Equal(t, http.StatusCreated, resp1.StatusCode)

		var project1 domain.Project
		json.NewDecoder(resp1.Body).Decode(&project1)
		assert.Equal(t, projectKey, project1.Key)

		// 2. User 2 Creates Project "Demo App" (SAME KEY)
		// This should SUCCEED now that keys are org-scoped
		body2 := map[string]interface{}{
			"name":           "Demo App 2",
			"key":            projectKey,
			"organizationId": org2.ID,
		}
		jsonBody2, _ := json.Marshal(body2)
		req2, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(jsonBody2))
		req2.Header.Set("Authorization", "Bearer "+token2)
		req2.Header.Set("Content-Type", "application/json")
		resp2, err := http.DefaultClient.Do(req2)
		require.NoError(t, err)
		defer resp2.Body.Close()
		assert.Equal(t, http.StatusCreated, resp2.StatusCode, "Should verify multi-tenancy allowance for duplicate keys")

		var project2 domain.Project
		json.NewDecoder(resp2.Body).Decode(&project2)
		assert.Equal(t, projectKey, project2.Key)
		assert.NotEqual(t, project1.ID, project2.ID)

		// 3. Verify Isolation (User 1 cannot see User 2's project)
		reqList, _ := http.NewRequest("GET", server.URL+"/api/v1/projects", nil)
		reqList.Header.Set("Authorization", "Bearer "+token1)
		respList, err := http.DefaultClient.Do(reqList)
		require.NoError(t, err)
		defer respList.Body.Close()

		var projects []domain.Project
		json.NewDecoder(respList.Body).Decode(&projects)

		assert.Len(t, projects, 1)
		assert.Equal(t, project1.ID, projects[0].ID)
	})

	t.Run("Get Project Constraints", func(t *testing.T) {
		// Verify 404/Access Denied for accessing another org's project
		// We need to create a project first (already done in prev step, or new one)
		// Let's use clean state logic if we want, but sharing 'server' means shared DB state unless we wrap in subtest setup?
		// Actually GetTestDB wipes the DB. But here we called GetTestDB ONCE at the top.
		// So data persists between t.Run subtests unless we clear it.
		// For this suite, persisting user setup is fine.

		randomID := uuid.New()
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+randomID.String(), nil)
		req.Header.Set("Authorization", "Bearer "+token1)
		resp, _ := http.DefaultClient.Do(req)
		// Assuming Get returns 404 for random ID
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("Default Environments", func(t *testing.T) {
		// User 1 created a project. Verify environments were created.
		// We need the project ID from step 1. But variables are scoped.
		// Let's just list projects for User 1 and get the first one.

		reqList, _ := http.NewRequest("GET", server.URL+"/api/v1/projects", nil)
		reqList.Header.Set("Authorization", "Bearer "+token1)
		respList, _ := http.DefaultClient.Do(reqList)
		var projects []domain.Project
		json.NewDecoder(respList.Body).Decode(&projects)
		projectID := projects[0].ID

		reqEnv, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+projectID.String()+"/environments", nil)
		reqEnv.Header.Set("Authorization", "Bearer "+token1)
		respEnv, _ := http.DefaultClient.Do(reqEnv)
		assert.Equal(t, http.StatusOK, respEnv.StatusCode)

		var envs []domain.Environment
		json.NewDecoder(respEnv.Body).Decode(&envs)

		// Expect 'Development', 'Staging', 'Production'
		assert.Len(t, envs, 3)
		keys := make(map[string]bool)
		for _, e := range envs {
			keys[e.Key] = true
		}
		assert.True(t, keys["development"])
		assert.True(t, keys["staging"])
		assert.True(t, keys["production"])
	})
}
