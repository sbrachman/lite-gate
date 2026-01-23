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

func TestExhaustiveScenarios(t *testing.T) {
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

	token := register("Scenario Maker", "scenario@example.com")
	authHeaders := func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
	}

	// 1. Setup Infrastructure
	flagKey := "advanced-feature"
	getOrg := func() domain.Organization {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var orgs []domain.Organization
		json.NewDecoder(resp.Body).Decode(&orgs)
		return orgs[0]
	}
	org := getOrg()

	createProject := func(name, key string) domain.Project {
		body, _ := json.Marshal(map[string]interface{}{
			"name": name, "key": key, "organizationId": org.ID,
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(body))
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var proj domain.Project
		json.NewDecoder(resp.Body).Decode(&proj)
		return proj
	}
	project := createProject("Exhaustive App", "exhaustive-app")

	getEnvs := func(pID uuid.UUID) []domain.Environment {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+pID.String()+"/environments", nil)
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var envs []domain.Environment
		json.NewDecoder(resp.Body).Decode(&envs)
		return envs
	}
	envs := getEnvs(project.ID)
	var stagingEnv, prodEnv domain.Environment
	for _, e := range envs {
		if e.Key == "staging" {
			stagingEnv = e
		} else if e.Key == "production" {
			prodEnv = e
		}
	}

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

	t.Run("Scenario 1: Complex Multi-Segment Rollout", func(t *testing.T) {
		// A. Create Segments
		createSegment := func(name, key, condition string) domain.Segment {
			body, _ := json.Marshal(map[string]interface{}{
				"name": name, "key": key, "rules": []map[string]interface{}{
					{"condition": condition},
				},
			})
			req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/segments", bytes.NewReader(body))
			authHeaders(req)
			resp, _ := http.DefaultClient.Do(req)
			defer resp.Body.Close()
			var seg domain.Segment
			json.NewDecoder(resp.Body).Decode(&seg)
			return seg
		}

		betaTesters := createSegment("Beta Testers", "beta-testers", "user.beta == true")
		internalUsers := createSegment("Internal Users", "internal-users", "user.email.endsWith('@litegate.com')")

		// B. Create Flag
		bodyFlag, _ := json.Marshal(map[string]interface{}{
			"name":         "Advanced Feature",
			"key":          flagKey,
			"type":         "boolean",
			"defaultValue": false,
		})
		reqFlag, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(bodyFlag))
		authHeaders(reqFlag)
		respFlag, _ := http.DefaultClient.Do(reqFlag)
		defer respFlag.Body.Close()
		var flag domain.Flag
		json.NewDecoder(respFlag.Body).Decode(&flag)

		// C. Setup Rules in Staging
		// Rule 1: Internal Users -> Always True
		// Rule 2: Beta Testers -> 50% Rollout True

		rule1Body, _ := json.Marshal(map[string]interface{}{
			"name":       "Internal Force On",
			"segmentIds": []uuid.UUID{internalUsers.ID},
			"serveValue": true,
			"priority":   0,
		})
		reqRule1, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+stagingEnv.ID.String()+"/rules", bytes.NewReader(rule1Body))
		authHeaders(reqRule1)
		respRule1, _ := http.DefaultClient.Do(reqRule1)
		require.Equal(t, http.StatusCreated, respRule1.StatusCode)

		rule2Body, _ := json.Marshal(map[string]interface{}{
			"name":       "Beta Users Enabled",
			"segmentIds": []uuid.UUID{betaTesters.ID},
			"serveValue": true,
			"priority":   1,
		})
		reqRule2, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+stagingEnv.ID.String()+"/rules", bytes.NewReader(rule2Body))
		authHeaders(reqRule2)
		respRule2, _ := http.DefaultClient.Do(reqRule2)
		require.Equal(t, http.StatusCreated, respRule2.StatusCode)

		// Enable in Staging
		toggleBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
		reqToggle, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+stagingEnv.ID.String(), bytes.NewReader(toggleBody))
		authHeaders(reqToggle)
		http.DefaultClient.Do(reqToggle)

		// D. Batch SDK Verification
		sdkVerify := func(envKey string, userKey string, attributes map[string]interface{}) domain.FlagEvaluation {
			evalBody, _ := json.Marshal(map[string]interface{}{
				"flagKey": flagKey,
				"context": map[string]interface{}{
					"entities": map[string]interface{}{
						"user": map[string]interface{}{
							"key":        userKey,
							"attributes": attributes,
						},
					},
				},
			})
			req, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBody))
			req.Header.Set("X-SDK-Key", envKey)
			resp, _ := http.DefaultClient.Do(req)
			defer resp.Body.Close()
			var res domain.FlagEvaluation
			json.NewDecoder(resp.Body).Decode(&res)
			return res
		}

		// 1. Internal user should ALWAYS be true
		res1 := sdkVerify(stagingRawSDKKey, "user-int-1", map[string]interface{}{"email": "alice@litegate.com"})
		assert.Equal(t, true, res1.Value)
		assert.Equal(t, "rule_match", res1.Reason)

		// 2. Non-beta user should ALWAYS be false (default)
		res2 := sdkVerify(stagingRawSDKKey, "user-ext-1", map[string]interface{}{"email": "bob@gmail.com"})
		assert.Equal(t, false, res2.Value)

		// 3. Beta user should now get true (no rule-level rollout anymore)
		resBeta := sdkVerify(stagingRawSDKKey, "beta-user-1", map[string]interface{}{"beta": true})
		assert.Equal(t, true, resBeta.Value)
		assert.Equal(t, "rule_match", resBeta.Reason)

		// 4. Production should still be disabled
		resProd := sdkVerify(prodRawSDKKey, "admin@litegate.com", map[string]interface{}{"email": "admin@litegate.com"})
		assert.Equal(t, false, resProd.Value)
		assert.Equal(t, "disabled", resProd.Reason)
	})

	t.Run("Scenario 2: Multi-Tenant Isolation with real DB", func(t *testing.T) {
		token2 := register("Attacker", "attacker@evil.com")
		authHeaders2 := func(req *http.Request) {
			req.Header.Set("Authorization", "Bearer "+token2)
			req.Header.Set("Content-Type", "application/json")
		}

		// Attacker gets their own org
		reqOrg2, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		authHeaders2(reqOrg2)
		respOrg2, _ := http.DefaultClient.Do(reqOrg2)
		var orgs2 []domain.Organization
		json.NewDecoder(respOrg2.Body).Decode(&orgs2)
		org2ID := orgs2[0].ID
		assert.NotEqual(t, org.ID, org2ID)

		// Attempt to access project of User 1
		reqEvil, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String(), nil)
		authHeaders2(reqEvil)
		respEvil, _ := http.DefaultClient.Do(reqEvil)
		assert.Equal(t, http.StatusForbidden, respEvil.StatusCode)

		// Attempt to list flags of Project 1
		reqEvil2, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", nil)
		authHeaders2(reqEvil2)
		respEvil2, _ := http.DefaultClient.Do(reqEvil2)
		assert.Equal(t, http.StatusForbidden, respEvil2.StatusCode)

		// Attempt to use SDK key of User 1 (Server Side)
		evalBody, _ := json.Marshal(map[string]interface{}{
			"flagKey": flagKey,
			"context": map[string]interface{}{"entities": map[string]interface{}{"user": map[string]interface{}{"key": "u1"}}},
		})
		reqSDK, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBody))
		reqSDK.Header.Set("X-SDK-Key", stagingRawSDKKey)
		respSDK, _ := http.DefaultClient.Do(reqSDK)
		// SDK evaluation itself doesn't check 'who' call it if the key is valid,
		// but the key itself identifies an environment.
		// Isolation here means Environment ID must belong to Project 1.
		assert.Equal(t, http.StatusOK, respSDK.StatusCode)
		// Wait, if an attacker has the SDK key, they can evaluate flags. That's by design for SDKs.
		// BUT an attacker should not be able to ROTATE user 1's SDK key or SEE it in the UI.

		reqRotate, _ := http.NewRequest("POST", server.URL+"/api/v1/environments/"+stagingEnv.ID.String()+"/rotate-key", nil)
		authHeaders2(reqRotate)
		respRotate, _ := http.DefaultClient.Do(reqRotate)
		assert.Equal(t, http.StatusForbidden, respRotate.StatusCode)

		// Attempt to delete User 1's organization
		reqDeleteOrg, _ := http.NewRequest("DELETE", server.URL+"/api/v1/organizations/"+org.ID.String(), nil)
		authHeaders2(reqDeleteOrg)
		respDeleteOrg, _ := http.DefaultClient.Do(reqDeleteOrg)
		// Depending on implementation, might be 403 or 404
		assert.True(t, respDeleteOrg.StatusCode == http.StatusForbidden || respDeleteOrg.StatusCode == http.StatusNotFound)
	})

	t.Run("Scenario 3: Audit Log Veracity", func(t *testing.T) {
		// Perform a change
		updateBody, _ := json.Marshal(map[string]interface{}{
			"name": "Updated Advanced Feature",
		})
		// Need User 1's flag ID
		// Find flag by key
		reqFlag, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", nil)
		authHeaders(reqFlag)
		respFlag, _ := http.DefaultClient.Do(reqFlag)
		var flags []domain.Flag
		json.NewDecoder(respFlag.Body).Decode(&flags)
		flagID := flags[0].ID

		reqUpdate, _ := http.NewRequest("PUT", server.URL+"/api/v1/flags/"+flagID.String(), bytes.NewReader(updateBody))
		authHeaders(reqUpdate)
		http.DefaultClient.Do(reqUpdate)

		// Check Audit Logs via Project endpoint
		reqAudit, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/audit", nil)
		authHeaders(reqAudit)
		respAudit, _ := http.DefaultClient.Do(reqAudit)
		assert.Equal(t, http.StatusOK, respAudit.StatusCode)

		var auditLogs []domain.AuditLog
		json.NewDecoder(respAudit.Body).Decode(&auditLogs)
		assert.NotEmpty(t, auditLogs)
		// Most recent should be flag update
		found := false
		for _, log := range auditLogs {
			if log.Action == "flag.updated" || log.EntityID == flagID {
				found = true
				break
			}
		}
		assert.True(t, found, "Audit log for flag update not found")
	})
}
