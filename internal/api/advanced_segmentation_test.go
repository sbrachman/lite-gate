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

func TestAdvancedSegmentationIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// 1. Setup: Register, Project, Env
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
	token := register("PM", "pm@saas.com")

	authHeaders := func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
	}

	getOrgID := func() uuid.UUID {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var orgs []domain.Organization
		json.NewDecoder(resp.Body).Decode(&orgs)
		return orgs[0].ID
	}
	orgID := getOrgID()

	createProject := func() domain.Project {
		body, _ := json.Marshal(map[string]interface{}{
			"name": "SaaS App", "key": "saas-app", "organizationId": orgID,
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

	getEnvs := func() []domain.Environment {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/environments", nil)
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var envs []domain.Environment
		json.NewDecoder(resp.Body).Decode(&envs)
		return envs
	}

	rotateSDKKey := func(envID uuid.UUID) string {
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/environments/"+envID.String()+"/rotate-key", nil)
		authHeaders(req)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var env domain.Environment
		json.NewDecoder(resp.Body).Decode(&env)
		return env.RawSDKKey
	}

	envs := getEnvs()
	var devEnv domain.Environment
	for _, e := range envs {
		if e.Key == "development" {
			devEnv = e
		}
	}
	devEnvRawSDKKey := rotateSDKKey(devEnv.ID)

	// 2. Create Segment "Beta Testers"
	// Rule 1: user.email endsWith "@beta.com"
	// Rule 2: user.subscription_tier == "platinum"
	segmentBody, _ := json.Marshal(map[string]interface{}{
		"name": "Beta Testers",
		"key":  "beta-testers",
		"rules": []map[string]interface{}{
			{"condition": "user.email.endsWith(\"@beta.com\")"},
			{"condition": "user.subscription_tier == \"platinum\""},
		},
	})
	reqSeg, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/segments", bytes.NewReader(segmentBody))
	authHeaders(reqSeg)
	respSeg, _ := http.DefaultClient.Do(reqSeg)
	defer respSeg.Body.Close()
	var segment domain.Segment
	json.NewDecoder(respSeg.Body).Decode(&segment)
	assert.Equal(t, "beta-testers", segment.Key)
	require.Len(t, segment.Rules, 2)

	// 3. Create Flag "beta-dashboard" and link to Segment
	flagBody, _ := json.Marshal(map[string]interface{}{
		"name":         "Beta Dashboard",
		"key":          "beta-dashboard",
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
	defer respFlag.Body.Close()
	var flag domain.Flag
	json.NewDecoder(respFlag.Body).Decode(&flag)

	// Enable flag in Dev
	toggleBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
	reqToggle, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+devEnv.ID.String(), bytes.NewReader(toggleBody))
	authHeaders(reqToggle)
	http.DefaultClient.Do(reqToggle)

	// Add Rule: If in Segment "Beta Testers" -> Serve True
	ruleBody, _ := json.Marshal(map[string]interface{}{
		"condition":  "true", // Use dummy condition, segment enrollment handles the rest
		"serveValue": true,
		"segmentIds": []uuid.UUID{segment.ID},
	})
	reqRule, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+devEnv.ID.String()+"/rules", bytes.NewReader(ruleBody))
	authHeaders(reqRule)
	respRule, _ := http.DefaultClient.Do(reqRule)
	assert.Equal(t, http.StatusCreated, respRule.StatusCode)

	// 4. Validation (SDK Evaluation)
	evaluate := func(context map[string]interface{}) domain.FlagEvaluation {
		evalBody, _ := json.Marshal(map[string]interface{}{
			"flagKey": "beta-dashboard",
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": context,
				},
			},
		})
		req, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBody))
		req.Header.Set("X-SDK-Key", devEnvRawSDKKey)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		var res domain.FlagEvaluation
		json.NewDecoder(resp.Body).Decode(&res)
		return res
	}

	// Case 1: Matching email
	res1 := evaluate(map[string]interface{}{"key": "u1", "attributes": map[string]interface{}{"email": "alice@beta.com"}})
	assert.Equal(t, true, res1.Value)
	assert.Equal(t, "rule_match", res1.Reason)

	// Case 2: Matching tier
	res2 := evaluate(map[string]interface{}{"key": "u2", "attributes": map[string]interface{}{"subscription_tier": "platinum"}})
	assert.Equal(t, true, res2.Value)

	// Case 3: No match
	res3 := evaluate(map[string]interface{}{"key": "u3", "attributes": map[string]interface{}{"email": "bob@gmail.com", "subscription_tier": "free"}})
	assert.Equal(t, false, res3.Value)

	// 5. Modification: Update Segment (remove subscription_tier rule)
	updatedSegmentBody, _ := json.Marshal(map[string]interface{}{
		"rules": []map[string]interface{}{
			{"condition": "user.email endsWith \"@beta.com\""},
		},
	})
	reqUpdateSeg, _ := http.NewRequest("PUT", server.URL+"/api/v1/segments/"+segment.ID.String(), bytes.NewReader(updatedSegmentBody))
	authHeaders(reqUpdateSeg)
	respUpdateSeg, _ := http.DefaultClient.Do(reqUpdateSeg)
	assert.Equal(t, http.StatusOK, respUpdateSeg.StatusCode)

	// 6. Re-verify
	// Case 2 (Platinum tier) should now be FALSE
	res2Updated := evaluate(map[string]interface{}{"key": "u2", "attributes": map[string]interface{}{"subscription_tier": "platinum"}})
	assert.Equal(t, false, res2Updated.Value, "Should no longer match after removing segment rule")
}
