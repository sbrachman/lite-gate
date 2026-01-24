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

func TestFeatureLaunchLifecycleIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// Helper: Register User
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

	// 1. Register and get token
	token := register("Product Manager", "pm@ecommerce.com")

	// Helper: Headers
	authHeaders := func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
	}

	// 2. Get Organization
	reqOrg, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
	authHeaders(reqOrg)
	respOrg, _ := http.DefaultClient.Do(reqOrg)
	defer respOrg.Body.Close()
	var orgs []domain.Organization
	json.NewDecoder(respOrg.Body).Decode(&orgs)
	require.NotEmpty(t, orgs)
	orgID := orgs[0].ID

	// 3. Create Project "EcommercePlatform"
	bodyProj, _ := json.Marshal(map[string]interface{}{
		"name": "EcommercePlatform", "key": "ecommerce-platform", "organizationId": orgID,
	})
	reqProj, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(bodyProj))
	authHeaders(reqProj)
	respProj, _ := http.DefaultClient.Do(reqProj)
	defer respProj.Body.Close()
	var project domain.Project
	json.NewDecoder(respProj.Body).Decode(&project)
	assert.Equal(t, "EcommercePlatform", project.Name)

	// 4. Get Environments
	reqEnvs, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/environments", nil)
	authHeaders(reqEnvs)
	respEnvs, _ := http.DefaultClient.Do(reqEnvs)
	defer respEnvs.Body.Close()
	var envs []domain.Environment
	json.NewDecoder(respEnvs.Body).Decode(&envs)
	require.Len(t, envs, 3) // Development, Staging, Production

	var stagingEnv, prodEnv domain.Environment
	for _, e := range envs {
		if e.Key == "staging" {
			stagingEnv = e
		} else if e.Key == "production" {
			prodEnv = e
		}
	}
	require.NotEqual(t, uuid.Nil, stagingEnv.ID)
	require.NotEqual(t, uuid.Nil, prodEnv.ID)

	// Helper: Rotate SDK key to get raw key
	rotateSDKKey := func(envID uuid.UUID) string {
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/environments/"+envID.String()+"/rotate-key", nil)
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var env domain.Environment
		json.NewDecoder(resp.Body).Decode(&env)
		return env.RawSDKKey
	}
	stagingRawSDKKey := rotateSDKKey(stagingEnv.ID)
	prodRawSDKKey := rotateSDKKey(prodEnv.ID)

	// 5. Create Boolean Flag "new-checkout-flow"
	// Default value is FALSE
	flagKey := "new-checkout-flow"
	bodyFlag, _ := json.Marshal(map[string]interface{}{
		"name":         "New Checkout Flow",
		"key":          flagKey,
		"type":         "boolean",
		"defaultValue": false,
		"variations": []map[string]interface{}{
			{"name": "Off", "value": false},
			{"name": "On", "value": true},
		},
	})
	reqFlag, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(bodyFlag))
	authHeaders(reqFlag)
	respFlag, _ := http.DefaultClient.Do(reqFlag)
	defer respFlag.Body.Close()
	var flag domain.Flag
	json.NewDecoder(respFlag.Body).Decode(&flag)
	assert.Equal(t, flagKey, flag.Key)

	// 6. Enable in Staging, Keep Disabled in Production
	toggleStaging, _ := json.Marshal(map[string]interface{}{"enabled": true})
	reqToggleStaging, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+stagingEnv.ID.String(), bytes.NewReader(toggleStaging))
	authHeaders(reqToggleStaging)
	respToggleStaging, _ := http.DefaultClient.Do(reqToggleStaging)
	assert.Equal(t, http.StatusOK, respToggleStaging.StatusCode)

	// Verify Production starts disabled
	reqFlagWithEnv, _ := http.NewRequest("GET", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+prodEnv.ID.String(), nil)
	authHeaders(reqFlagWithEnv)
	respFlagWithEnv, _ := http.DefaultClient.Do(reqFlagWithEnv)
	var flagProd struct {
		Enabled bool `json:"enabled"`
	}
	json.NewDecoder(respFlagWithEnv.Body).Decode(&flagProd)
	assert.False(t, flagProd.Enabled)

	// 7. Add Targeting Rule in Staging: user.email contains "@internal.com" -> Serve True
	bodyRule, _ := json.Marshal(map[string]interface{}{
		"name":       "Internal Testers",
		"condition":  "user.email contains \"@internal.com\"",
		"serveValue": true,
	})
	reqRule, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+stagingEnv.ID.String()+"/rules", bytes.NewReader(bodyRule))
	authHeaders(reqRule)
	respRule, _ := http.DefaultClient.Do(reqRule)
	assert.Equal(t, http.StatusCreated, respRule.StatusCode)

	// 8. SDK Evaluation Verifications

	// Case A: Staging + Internal Email -> Match (True)
	evalStagingMatch, _ := json.Marshal(map[string]interface{}{
		"flagKey": flagKey,
		"context": map[string]interface{}{
			"entities": map[string]interface{}{
				"user": map[string]interface{}{
					"key": "user-1",
					"attributes": map[string]interface{}{
						"email": "dev@internal.com",
					},
				},
			},
		},
	})
	reqEval1, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalStagingMatch))
	reqEval1.Header.Set("X-SDK-Key", stagingRawSDKKey)
	respEval1, _ := http.DefaultClient.Do(reqEval1)
	var res1 domain.FlagEvaluation
	json.NewDecoder(respEval1.Body).Decode(&res1)
	assert.Equal(t, true, res1.Value)
	assert.Equal(t, "rule_match", res1.Reason)

	// Case B: Staging + External Email -> No Match (Default False)
	evalStagingNoMatch, _ := json.Marshal(map[string]interface{}{
		"flagKey": flagKey,
		"context": map[string]interface{}{
			"entities": map[string]interface{}{
				"user": map[string]interface{}{
					"key": "user-2",
					"attributes": map[string]interface{}{
						"email": "user@gmail.com",
					},
				},
			},
		},
	})
	reqEval2, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalStagingNoMatch))
	reqEval2.Header.Set("X-SDK-Key", stagingRawSDKKey)
	respEval2, _ := http.DefaultClient.Do(reqEval2)
	var res2 domain.FlagEvaluation
	json.NewDecoder(respEval2.Body).Decode(&res2)
	assert.Equal(t, false, res2.Value)
	assert.Equal(t, "default", res2.Reason)

	// Case C: Production + Internal Email -> Disabled (False)
	evalProd, _ := json.Marshal(map[string]interface{}{
		"flagKey": flagKey,
		"context": map[string]interface{}{
			"entities": map[string]interface{}{
				"user": map[string]interface{}{
					"key": "user-1",
					"attributes": map[string]interface{}{
						"email": "dev@internal.com",
					},
				},
			},
		},
	})
	reqEval3, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalProd))
	reqEval3.Header.Set("X-SDK-Key", prodRawSDKKey)
	respEval3, _ := http.DefaultClient.Do(reqEval3)
	var res3 domain.FlagEvaluation
	json.NewDecoder(respEval3.Body).Decode(&res3)
	assert.Equal(t, false, res3.Value)
	assert.Equal(t, "disabled", res3.Reason)
}
