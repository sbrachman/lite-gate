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

func TestServeValueRuleCreation(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// Helper to register and get token
	register := func(name, email string) string {
		body, _ := json.Marshal(map[string]string{
			"email": email, "password": "Password123!", "name": name,
		})
		resp, err := http.Post(server.URL+"/auth/register", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()
		var authResp struct {
			Token string `json:"token"`
		}
		json.NewDecoder(resp.Body).Decode(&authResp)
		return authResp.Token
	}
	token := register("TestUser", "test-serve@example.com")

	authHeaders := func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
	}

	// Get org
	getOrgID := func() string {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var orgs []domain.Organization
		json.NewDecoder(resp.Body).Decode(&orgs)
		return orgs[0].ID.String()
	}
	orgID := getOrgID()

	// Create project
	createProject := func() domain.Project {
		body, _ := json.Marshal(map[string]interface{}{
			"name": "Test App", "key": "test-serve-app", "organizationId": orgID,
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(body))
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var proj domain.Project
		json.NewDecoder(resp.Body).Decode(&proj)
		return proj
	}
	project := createProject()

	// Get environments
	getEnvs := func() []domain.Environment {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/environments", nil)
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var envs []domain.Environment
		json.NewDecoder(resp.Body).Decode(&envs)
		return envs
	}
	envs := getEnvs()
	require.NotEmpty(t, envs)
	env := envs[0]

	// Test creating flag with string type
	t.Run("Create rule with string serveValue", func(t *testing.T) {
		// Create a string flag
		flagBody, _ := json.Marshal(map[string]interface{}{
			"name":         "Welcome Message",
			"key":          "welcome-message",
			"type":         "string",
			"defaultValue": "default-welcome",
			"variations": []map[string]interface{}{
				{"name": "Default", "value": "default-welcome"},
			},
		})
		reqFlag, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(flagBody))
		authHeaders(reqFlag)
		respFlag, _ := http.DefaultClient.Do(reqFlag)
		require.Equal(t, http.StatusCreated, respFlag.StatusCode)

		var flag domain.Flag
		json.NewDecoder(respFlag.Body).Decode(&flag)
		respFlag.Body.Close()

		// Enable flag
		toggleBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
		reqToggle, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+env.ID.String(), bytes.NewReader(toggleBody))
		authHeaders(reqToggle)
		http.DefaultClient.Do(reqToggle)

		// Create rule with serveValue (not variationId)
		ruleBody, _ := json.Marshal(map[string]interface{}{
			"name":       "US Users",
			"condition":  "user.country == \"US\"",
			"serveValue": "welcome-us",
		})
		reqRule, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+env.ID.String()+"/rules", bytes.NewReader(ruleBody))
		authHeaders(reqRule)
		respRule, err := http.DefaultClient.Do(reqRule)
		require.NoError(t, err)
		defer respRule.Body.Close()

		// Read body for debugging
		var bodyContent map[string]interface{}
		json.NewDecoder(respRule.Body).Decode(&bodyContent)

		assert.Equal(t, http.StatusCreated, respRule.StatusCode, "Response body: %v", bodyContent)

		if respRule.StatusCode == http.StatusCreated {
			assert.Equal(t, "welcome-us", bodyContent["serveValue"])
		}
	})

	t.Run("Create rule with boolean serveValue", func(t *testing.T) {
		// Create a boolean flag
		flagBody, _ := json.Marshal(map[string]interface{}{
			"name":         "Premium Feature",
			"key":          "premium-feature",
			"type":         "boolean",
			"defaultValue": false,
			"variations": []map[string]interface{}{
				{"name": "Off", "value": false},
				{"name": "On", "value": true},
			},
		})
		reqFlag, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(flagBody))
		authHeaders(reqFlag)
		respFlag, _ := http.DefaultClient.Do(reqFlag)
		require.Equal(t, http.StatusCreated, respFlag.StatusCode)

		var flag domain.Flag
		json.NewDecoder(respFlag.Body).Decode(&flag)
		respFlag.Body.Close()

		// Create rule with boolean serveValue
		ruleBody, _ := json.Marshal(map[string]interface{}{
			"name":       "Premium Users",
			"condition":  "user.tier == \"premium\"",
			"serveValue": true,
		})
		reqRule, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+envs[0].ID.String()+"/rules", bytes.NewReader(ruleBody))
		authHeaders(reqRule)
		respRule, err := http.DefaultClient.Do(reqRule)
		require.NoError(t, err)
		defer respRule.Body.Close()

		var bodyContent map[string]interface{}
		json.NewDecoder(respRule.Body).Decode(&bodyContent)

		assert.Equal(t, http.StatusCreated, respRule.StatusCode, "Response body: %v", bodyContent)

		if respRule.StatusCode == http.StatusCreated {
			assert.Equal(t, true, bodyContent["serveValue"])
		}
	})
}
