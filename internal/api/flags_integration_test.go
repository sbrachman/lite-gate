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
			"email": email, "password": "password123", "name": name,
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
	envs := getEnvs()
	var stagingEnv domain.Environment
	for _, e := range envs {
		if e.Key == "staging" {
			stagingEnv = e
		}
	}

	t.Run("Flag CRUD & Evaluation", func(t *testing.T) {
		flagKey := "feature-x"

		// 1. Create Flag
		body, _ := json.Marshal(map[string]interface{}{
			"name":         "Feature X",
			"key":          flagKey,
			"description":  "My cool feature",
			"type":         "boolean",
			"defaultValue": false,
			"variations": []map[string]interface{}{
				{"name": "True", "value": true},
				{"name": "False", "value": false},
			},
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
		// Need variation ID (On/Off). Assuming Boolean flag has 2 variations created by default?
		// Check created flag variations
		assert.Len(t, flag.Variations, 2)
		trueVariationID := flag.Variations[0].ID // Usually true/false order depends on impl, but let's assume 0 is true for now or check value
		if flag.Variations[0].Value != true {
			trueVariationID = flag.Variations[1].ID
		}

		ruleBody, _ := json.Marshal(map[string]interface{}{
			"condition":   "user.email contains \"internal\"",
			"variationId": trueVariationID,
			"priority":    1,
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
		reqEvalA.Header.Set("X-SDK-Key", stagingEnv.SDKKey)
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
		reqEvalB.Header.Set("X-SDK-Key", stagingEnv.SDKKey)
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
			"variations": []map[string]interface{}{
				{"name": "Red", "value": "red"},
				{"name": "Blue", "value": "blue"},
				{"name": "Green", "value": "green"},
			},
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var flag domain.Flag
		json.NewDecoder(resp.Body).Decode(&flag)
		assert.Len(t, flag.Variations, 3)

		// 2. Enable in Staging
		toggleBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
		reqToggle, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+stagingEnv.ID.String(), bytes.NewReader(toggleBody))
		reqToggle.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(reqToggle)

		// 3. Add Rule: If email ends with @company.com -> Blue
		var blueVarID uuid.UUID
		for _, v := range flag.Variations {
			if v.Value == "blue" {
				blueVarID = v.ID
				break
			}
		}

		ruleBody, _ := json.Marshal(map[string]interface{}{
			"condition":   "user.email endsWith \"@company.com\"",
			"variationId": blueVarID,
			"priority":    1,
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
		reqEvalA.Header.Set("X-SDK-Key", stagingEnv.SDKKey)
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
		reqEvalB.Header.Set("X-SDK-Key", stagingEnv.SDKKey)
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
			"variations": []map[string]interface{}{
				{"name": "Standard", "value": 100},
				{"name": "High", "value": 500},
				{"name": "Critical", "value": 1000},
			},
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
		var criticalVarID uuid.UUID
		for _, v := range flag.Variations {
			if val, ok := v.Value.(float64); ok && val == 1000 {
				criticalVarID = v.ID
				break
			}
		}

		ruleBody, _ := json.Marshal(map[string]interface{}{
			"condition":   "user.usage > 50",
			"variationId": criticalVarID,
			"priority":    1,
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
		reqEvalA.Header.Set("X-SDK-Key", stagingEnv.SDKKey)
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
		reqEvalB.Header.Set("X-SDK-Key", stagingEnv.SDKKey)
		respEvalB, _ := http.DefaultClient.Do(reqEvalB)
		var resultB map[string]interface{}
		json.NewDecoder(respEvalB.Body).Decode(&resultB)
		assert.Equal(t, float64(100), resultB["value"])
	})
}
