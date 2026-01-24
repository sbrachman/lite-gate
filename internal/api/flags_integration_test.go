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

func TestFlagsIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// 1. Setup Data: User, Org, Project, Env
	register := func(name, email string) string {
		body, _ := json.Marshal(map[string]string{
			"email": email, "password": "Password123!", "name": name,
		})
		resp, err := http.Post(server.URL+"/auth/register", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		var authResp struct {
			Token string `json:"token"`
		}
		json.NewDecoder(resp.Body).Decode(&authResp)
		return authResp.Token
	}
	token := register("Admin", "admin@litegate.io")

	getOrgID := func() uuid.UUID {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var orgs []domain.Organization
		json.NewDecoder(resp.Body).Decode(&orgs)
		return orgs[0].ID
	}
	orgID := getOrgID()

	createProject := func() domain.Project {
		body, _ := json.Marshal(map[string]interface{}{
			"name": "Flag Project", "key": "flag-proj", "organizationId": orgID,
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var proj domain.Project
		json.NewDecoder(resp.Body).Decode(&proj)
		return proj
	}
	project := createProject()

	getEnvs := func() []domain.Environment {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/environments", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var envs []domain.Environment
		json.NewDecoder(resp.Body).Decode(&envs)
		return envs
	}

	rotateSDKKey := func(envID uuid.UUID) string {
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/environments/"+envID.String()+"/rotate-key", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var env domain.Environment
		json.NewDecoder(resp.Body).Decode(&env)
		return env.RawSDKKey
	}

	envs := getEnvs()
	var stagingEnv domain.Environment
	for _, e := range envs {
		if e.Key == "staging" {
			stagingEnv = e
		}
	}
	stagingRawSDKKey := rotateSDKKey(stagingEnv.ID)

	t.Run("Flag CRUD & Evaluation", func(t *testing.T) {
		flagKey := "feature-x"

		// 1. Create Flag
		body, _ := json.Marshal(map[string]interface{}{
			"name":         "Feature X",
			"key":          flagKey,
			"description":  "My cool feature",
			"type":         "boolean",
			"defaultValue": false,
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var flag domain.Flag
		json.NewDecoder(resp.Body).Decode(&flag)
		assert.Equal(t, flagKey, flag.Key)

		// 2. Enable in Staging
		toggleBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
		reqToggle, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+stagingEnv.ID.String(), bytes.NewReader(toggleBody))
		reqToggle.Header.Set("Authorization", "Bearer "+token)
		respToggle, _ := http.DefaultClient.Do(reqToggle)
		assert.Equal(t, http.StatusOK, respToggle.StatusCode)

		// 3. Add Targeting Rule (User Email contains "internal")
		ruleBody, _ := json.Marshal(map[string]interface{}{
			"condition":  "user.email contains \"internal\"",
			"serveValue": true,
			"priority":   1,
		})
		reqRule, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+stagingEnv.ID.String()+"/rules", bytes.NewReader(ruleBody))
		reqRule.Header.Set("Authorization", "Bearer "+token)
		respRule, _ := http.DefaultClient.Do(reqRule)
		assert.Equal(t, http.StatusCreated, respRule.StatusCode)

		// 4. SDK Evaluation
		// Case A: Internal User -> Match -> True
		evalBodyA, _ := json.Marshal(map[string]interface{}{
			"flagKey": flagKey,
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": map[string]interface{}{
						"key": "user-123",
						"attributes": map[string]interface{}{
							"email": "dev@internal.net",
						},
					},
				},
			},
		})
		reqEvalA, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBodyA))
		reqEvalA.Header.Set("X-SDK-Key", stagingRawSDKKey)
		respEvalA, _ := http.DefaultClient.Do(reqEvalA)
		assert.Equal(t, http.StatusOK, respEvalA.StatusCode)
		var resultA map[string]interface{}
		json.NewDecoder(respEvalA.Body).Decode(&resultA)
		assert.Equal(t, true, resultA["value"])
		assert.Equal(t, "rule_match", resultA["reason"])

		// Case B: External User -> No Match -> False (Default Off)
		// Wait, did we set default on/off? Boolean default is usually false.
		evalBodyB, _ := json.Marshal(map[string]interface{}{
			"flagKey": flagKey,
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": map[string]interface{}{
						"key": "user-456",
						"attributes": map[string]interface{}{
							"email": "user@gmail.com",
						},
					},
				},
			},
		})
		reqEvalB, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBodyB))
		reqEvalB.Header.Set("X-SDK-Key", stagingRawSDKKey)
		respEvalB, _ := http.DefaultClient.Do(reqEvalB)
		var resultB map[string]interface{}
		json.NewDecoder(respEvalB.Body).Decode(&resultB)
		assert.Equal(t, false, resultB["value"])
	})

	t.Run("String Flag Variations (Banner Color)", func(t *testing.T) {
		flagKey := "banner-color"

		// 1. Create String Flag
		body, _ := json.Marshal(map[string]interface{}{
			"name":         "Banner Color",
			"key":          flagKey,
			"description":  "Banner background color",
			"type":         "string",
			"defaultValue": "red", // Default is Red
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var flag domain.Flag
		json.NewDecoder(resp.Body).Decode(&flag)
		// 2. Enable in Staging
		toggleBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
		reqToggle, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+stagingEnv.ID.String(), bytes.NewReader(toggleBody))
		reqToggle.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(reqToggle)

		// 3. Add Rule: If email ends with @company.com -> Blue
		ruleBody, _ := json.Marshal(map[string]interface{}{
			"condition":  "user.email endsWith \"@company.com\"",
			"serveValue": "blue",
			"priority":   1,
		})
		reqRule, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+stagingEnv.ID.String()+"/rules", bytes.NewReader(ruleBody))
		reqRule.Header.Set("Authorization", "Bearer "+token)
		respRule, _ := http.DefaultClient.Do(reqRule)
		assert.Equal(t, http.StatusCreated, respRule.StatusCode)

		// 4. Evaluate
		// Case A: Employee -> Blue
		evalBodyA, _ := json.Marshal(map[string]interface{}{
			"flagKey": flagKey,
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": map[string]interface{}{
						"key": "emp-1",
						"attributes": map[string]interface{}{
							"email": "alice@company.com",
						},
					},
				},
			},
		})
		reqEvalA, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBodyA))
		reqEvalA.Header.Set("X-SDK-Key", stagingRawSDKKey)
		respEvalA, _ := http.DefaultClient.Do(reqEvalA)
		var resultA map[string]interface{}
		json.NewDecoder(respEvalA.Body).Decode(&resultA)
		assert.Equal(t, "blue", resultA["value"])
		assert.Equal(t, "rule_match", resultA["reason"])

		// Case B: Public User -> Red (Default)
		evalBodyB, _ := json.Marshal(map[string]interface{}{
			"flagKey": flagKey,
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": map[string]interface{}{
						"key": "user-pub",
						"attributes": map[string]interface{}{
							"email": "bob@gmail.com",
						},
					},
				},
			},
		})
		reqEvalB, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBodyB))
		reqEvalB.Header.Set("X-SDK-Key", stagingRawSDKKey)
		respEvalB, _ := http.DefaultClient.Do(reqEvalB)
		var resultB map[string]interface{}
		json.NewDecoder(respEvalB.Body).Decode(&resultB)
		assert.Equal(t, "red", resultB["value"])
		assert.Equal(t, "default", resultB["reason"]) // Reason is default, but since enabled it returns default variant
	})

	t.Run("Number Flag & Comparisons", func(t *testing.T) {
		flagKey := "timeout-ms"

		// 1. Create Number Flag
		body, _ := json.Marshal(map[string]interface{}{
			"name":         "Request Timeout",
			"key":          flagKey,
			"type":         "number",
			"defaultValue": 100, // Default 100ms
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var flag domain.Flag
		json.NewDecoder(resp.Body).Decode(&flag)

		// 2. Enable
		toggleBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
		reqToggle, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+stagingEnv.ID.String(), bytes.NewReader(toggleBody))
		reqToggle.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(reqToggle)

		// 3. Add Rule: If usage > 50 -> Critical (1000ms)
		// Note: "usage" will be a custom attribute
		ruleBody, _ := json.Marshal(map[string]interface{}{
			"condition":  "user.usage > 50",
			"serveValue": 1000,
			"priority":   1,
		})
		reqRule, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+stagingEnv.ID.String()+"/rules", bytes.NewReader(ruleBody))
		reqRule.Header.Set("Authorization", "Bearer "+token)
		respRule, _ := http.DefaultClient.Do(reqRule)
		assert.Equal(t, http.StatusCreated, respRule.StatusCode)

		// 4. Evaluate
		// Case A: High Usage (usage=80) -> Critical (1000)
		evalBodyA, _ := json.Marshal(map[string]interface{}{
			"flagKey": flagKey,
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": map[string]interface{}{
						"key": "power-user",
						"attributes": map[string]interface{}{
							"usage": 80,
						},
					},
				},
			},
		})
		reqEvalA, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBodyA))
		reqEvalA.Header.Set("X-SDK-Key", stagingRawSDKKey)
		respEvalA, _ := http.DefaultClient.Do(reqEvalA)
		var resultA map[string]interface{}
		json.NewDecoder(respEvalA.Body).Decode(&resultA)
		assert.Equal(t, float64(1000), resultA["value"])

		// Case B: Low Usage (usage=10) -> Standard (100)
		evalBodyB, _ := json.Marshal(map[string]interface{}{
			"flagKey": flagKey,
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": map[string]interface{}{
						"key": "casual-user",
						"attributes": map[string]interface{}{
							"usage": 10,
						},
					},
				},
			},
		})
		reqEvalB, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBodyB))
		reqEvalB.Header.Set("X-SDK-Key", stagingRawSDKKey)
		respEvalB, _ := http.DefaultClient.Do(reqEvalB)
		var resultB map[string]interface{}
		json.NewDecoder(respEvalB.Body).Decode(&resultB)
		assert.Equal(t, float64(100), resultB["value"])
	})

	t.Run("Flag Restore", func(t *testing.T) {
		flagKey := "restore-me"

		// 1. Create Flag
		body, _ := json.Marshal(map[string]interface{}{
			"name":         "Restore Me",
			"key":          flagKey,
			"type":         "boolean",
			"defaultValue": false,
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var flag domain.Flag
		json.NewDecoder(resp.Body).Decode(&flag)

		// 2. Delete it
		reqDel, _ := http.NewRequest("DELETE", server.URL+"/api/v1/flags/"+flag.ID.String(), nil)
		reqDel.Header.Set("Authorization", "Bearer "+token)
		respDel, err := http.DefaultClient.Do(reqDel)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNoContent, respDel.StatusCode)

		// 3. Verify it's deleted (but accessible)
		reqGet, _ := http.NewRequest("GET", server.URL+"/api/v1/flags/"+flag.ID.String(), nil)
		reqGet.Header.Set("Authorization", "Bearer "+token)
		respGet, err := http.DefaultClient.Do(reqGet)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, respGet.StatusCode)

		var deletedFlag domain.Flag
		json.NewDecoder(respGet.Body).Decode(&deletedFlag)
		assert.NotNil(t, deletedFlag.DeletedAt)

		// 4. Restore it (Checking the FIX for 404)
		reqRestore, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/restore", nil)
		reqRestore.Header.Set("Authorization", "Bearer "+token)
		respRestore, err := http.DefaultClient.Do(reqRestore)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, respRestore.StatusCode)

		var restoredFlag domain.Flag
		json.NewDecoder(respRestore.Body).Decode(&restoredFlag)
		assert.Nil(t, restoredFlag.DeletedAt)
	})
}
