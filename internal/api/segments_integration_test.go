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

func TestSegmentsIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// Data Setup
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
	token := register("Seg Admin", "seg@litegate.io")

	getOrgID := func() uuid.UUID {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var orgs []domain.Organization
		json.NewDecoder(resp.Body).Decode(&orgs)
		return orgs[0].ID
	}
	orgID := getOrgID()

	// Create Project & Get Env
	bodyProj, _ := json.Marshal(map[string]interface{}{"name": "Seg Proj", "key": "seg-proj", "organizationId": orgID})
	reqCreate, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(bodyProj))
	reqCreate.Header.Set("Authorization", "Bearer "+token)
	http.DefaultClient.Do(reqCreate)

	reqProjects, _ := http.NewRequest("GET", server.URL+"/api/v1/projects", nil)
	reqProjects.Header.Set("Authorization", "Bearer "+token)
	respProjects, _ := http.DefaultClient.Do(reqProjects)
	var projects []domain.Project
	json.NewDecoder(respProjects.Body).Decode(&projects)
	project := projects[0]

	reqEnvs, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/environments", nil)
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

	// Rotate SDK key to get the raw key (since hashed keys are stored in DB)
	reqRotate, _ := http.NewRequest("POST", server.URL+"/api/v1/environments/"+stagingEnv.ID.String()+"/rotate-key", nil)
	reqRotate.Header.Set("Authorization", "Bearer "+token)
	respRotate, _ := http.DefaultClient.Do(reqRotate)
	var rotatedEnv domain.Environment
	json.NewDecoder(respRotate.Body).Decode(&rotatedEnv)
	stagingEnv.RawSDKKey = rotatedEnv.RawSDKKey

	t.Run("Segment Lifecycle & Usage in Rules", func(t *testing.T) {
		// 1. Create Segment
		segBody, _ := json.Marshal(map[string]interface{}{
			"name":        "Beta Testers",
			"key":         "beta_testers",
			"projectID":   project.ID,
			"description": "Users in beta program",
			"rules": []map[string]interface{}{
				{"condition": "user.email contains \"@beta.com\""},
			},
		})
		reqSeg, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/segments", bytes.NewReader(segBody))
		reqSeg.Header.Set("Authorization", "Bearer "+token)
		respSeg, err := http.DefaultClient.Do(reqSeg)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, respSeg.StatusCode)

		var segment domain.Segment
		json.NewDecoder(respSeg.Body).Decode(&segment)

		// 2. Create Flag
		flagBody, _ := json.Marshal(map[string]interface{}{
			"name":         "Seg Flag",
			"key":          "seg-flag",
			"type":         "boolean",
			"defaultValue": false,
		})
		reqFlag, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(flagBody))
		reqFlag.Header.Set("Authorization", "Bearer "+token)
		respFlag, _ := http.DefaultClient.Do(reqFlag)
		var flag domain.Flag
		json.NewDecoder(respFlag.Body).Decode(&flag)

		// 3. Enable Flag
		enableBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
		reqEnable, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+stagingEnv.ID.String(), bytes.NewReader(enableBody))
		reqEnable.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(reqEnable)

		// 4. Add Rule using Segment
		ruleBody, _ := json.Marshal(map[string]interface{}{
			"segmentIds": []string{segment.ID.String()},
			"serveValue": true,
			"priority":   1,
			"condition":  "true",
		})
		reqRule, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+stagingEnv.ID.String()+"/rules", bytes.NewReader(ruleBody))
		reqRule.Header.Set("Authorization", "Bearer "+token)
		respRule, _ := http.DefaultClient.Do(reqRule)
		require.Equal(t, http.StatusCreated, respRule.StatusCode)

		// 5. Evaluate
		// Case A: User in Segment (email ends with @beta.com) -> True
		evalBodyA, _ := json.Marshal(map[string]interface{}{
			"flagKey": "seg-flag",
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": map[string]interface{}{
						"key": "user-beta",
						"attributes": map[string]interface{}{
							"email": "tester@beta.com",
						},
					},
				},
			},
		})
		reqEvalA, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBodyA))
		reqEvalA.Header.Set("X-SDK-Key", stagingEnv.RawSDKKey)
		respEvalA, _ := http.DefaultClient.Do(reqEvalA)
		var resA map[string]interface{}
		json.NewDecoder(respEvalA.Body).Decode(&resA)
		assert.Equal(t, true, resA["value"])
		assert.Equal(t, "rule_match", resA["reason"])

		// Case B: User NOT in Segment -> False
		evalBodyB, _ := json.Marshal(map[string]interface{}{
			"flagKey": "seg-flag",
			"context": map[string]interface{}{
				"entities": map[string]interface{}{
					"user": map[string]interface{}{
						"key": "user-reg",
						"attributes": map[string]interface{}{
							"email": "tester@others.com",
						},
					},
				},
			},
		})
		reqEvalB, _ := http.NewRequest("POST", server.URL+"/sdk/v1/evaluate", bytes.NewReader(evalBodyB))
		reqEvalB.Header.Set("X-SDK-Key", stagingEnv.RawSDKKey)
		respEvalB, _ := http.DefaultClient.Do(reqEvalB)
		var resB map[string]interface{}
		json.NewDecoder(respEvalB.Body).Decode(&resB)
		assert.Equal(t, false, resB["value"])
	})
}
