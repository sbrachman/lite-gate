package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/config"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuditIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// Helper for registration/token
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
	token := register("Auditor", "auditor@litegate.io")

	// Helper to get Org ID
	getOrgID := func() uuid.UUID {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var orgs []domain.Organization
		json.NewDecoder(resp.Body).Decode(&orgs)
		return orgs[0].ID
	}
	orgID := getOrgID()

	// Helper to create project
	createProject := func() domain.Project {
		body, _ := json.Marshal(map[string]interface{}{
			"name": "Audit Project", "key": "audit-proj", "organizationId": orgID,
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var proj domain.Project
		json.NewDecoder(resp.Body).Decode(&proj)
		return proj
	}
	project := createProject()

	// Helper to get environments
	getEnvs := func() []domain.Environment {
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/projects/"+project.ID.String()+"/environments", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var envs []domain.Environment
		json.NewDecoder(resp.Body).Decode(&envs)
		return envs
	}
	envs := getEnvs()
	var productionEnv domain.Environment
	for _, e := range envs {
		if e.Key == "production" {
			productionEnv = e
		}
	}

	// Helper to get audit logs
	getAuditLogs := func(entityType domain.AuditEntityType, entityID uuid.UUID) []domain.AuditLog {
		var url string
		switch entityType {
		case domain.AuditEntityFlag:
			url = fmt.Sprintf("%s/api/v1/flags/%s/audit", server.URL, entityID)
		case domain.AuditEntityProject:
			url = fmt.Sprintf("%s/api/v1/projects/%s/audit", server.URL, entityID)
		case domain.AuditEntityRule:
			url = fmt.Sprintf("%s/api/v1/rules/%s/audit", server.URL, entityID)
		case domain.AuditEntitySegment:
			url = fmt.Sprintf("%s/api/v1/segments/%s/audit", server.URL, entityID)
		}
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var logs []domain.AuditLog
		json.NewDecoder(resp.Body).Decode(&logs)
		return logs
	}

	t.Run("Flag Toggle and Rollout Auditing", func(t *testing.T) {
		// 1. Create Flag
		body, _ := json.Marshal(map[string]interface{}{
			"name":         "Audit Flag",
			"key":          "audit-flag",
			"type":         "boolean",
			"defaultValue": false,
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var flag domain.Flag
		json.NewDecoder(resp.Body).Decode(&flag)

		// 2. Toggle Flag
		toggleBody, _ := json.Marshal(map[string]interface{}{"enabled": true})
		reqToggle, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/toggle/"+productionEnv.ID.String(), bytes.NewReader(toggleBody))
		reqToggle.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(reqToggle)

		// 3. Set Rollout
		rolloutPercent := 25
		rolloutBody, _ := json.Marshal(map[string]interface{}{"percentage": rolloutPercent})
		reqRollout, _ := http.NewRequest("PUT", server.URL+"/api/v1/flags/"+flag.ID.String()+"/rollout/"+productionEnv.ID.String(), bytes.NewReader(rolloutBody))
		reqRollout.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(reqRollout)

		// 4. Verify Audit Logs
		logs := getAuditLogs(domain.AuditEntityFlag, flag.ID)

		var foundToggle, foundRollout bool
		for _, log := range logs {
			if log.Action == domain.AuditActionToggle {
				foundToggle = true
				var changes map[string]interface{}
				json.Unmarshal(log.Changes, &changes)
				assert.Equal(t, true, changes["enabled"])

				var metadata map[string]interface{}
				json.Unmarshal(log.Metadata, &metadata)
				assert.Equal(t, productionEnv.ID.String(), metadata["environmentId"])
			}
			if log.Action == domain.AuditActionRollout {
				foundRollout = true
				var changes map[string]interface{}
				json.Unmarshal(log.Changes, &changes)
				assert.Equal(t, float64(25), changes["rolloutPercentage"])
			}
		}
		assert.True(t, foundToggle, "Toggle audit log not found")
		assert.True(t, foundRollout, "Rollout audit log not found")
	})

	t.Run("Rule Reordering Auditing", func(t *testing.T) {
		// 1. Create Flag
		body, _ := json.Marshal(map[string]interface{}{
			"name":         "Reorder Flag",
			"key":          "reorder-flag",
			"type":         "boolean",
			"defaultValue": false,
			"variations": []map[string]interface{}{
				{"name": "True", "value": true},
				{"name": "False", "value": false},
			},
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/flags", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var flag domain.Flag
		json.NewDecoder(resp.Body).Decode(&flag)

		trueVarID := flag.Variations[0].ID
		if flag.Variations[0].Value != true {
			trueVarID = flag.Variations[1].ID
		}

		// 2. Add two rules
		addRule := func(name, condition string) uuid.UUID {
			rb, _ := json.Marshal(map[string]interface{}{
				"name":        name,
				"condition":   condition,
				"variationId": trueVarID,
				"priority":    100,
			})
			rq, _ := http.NewRequest("POST", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+productionEnv.ID.String()+"/rules", bytes.NewReader(rb))
			rq.Header.Set("Authorization", "Bearer "+token)
			rp, _ := http.DefaultClient.Do(rq)
			var rule domain.Rule
			json.NewDecoder(rp.Body).Decode(&rule)
			return rule.ID
		}

		rule1ID := addRule("Rule 1", "user.id == 1")
		rule2ID := addRule("Rule 2", "user.id == 2")

		// 3. Reorder rules
		reorderBody, _ := json.Marshal(map[string]interface{}{"ruleIds": []uuid.UUID{rule2ID, rule1ID}})
		reqReorder, _ := http.NewRequest("PUT", server.URL+"/api/v1/flags/"+flag.ID.String()+"/environments/"+productionEnv.ID.String()+"/rules/reorder", bytes.NewReader(reorderBody))
		reqReorder.Header.Set("Authorization", "Bearer "+token)
		resReorder, _ := http.DefaultClient.Do(reqReorder)
		assert.Equal(t, http.StatusOK, resReorder.StatusCode)

		// 4. Verify Audit logs
		// Reorder logs are associated with the flag (as it's flag-level order)
		logs := getAuditLogs(domain.AuditEntityRule, flag.ID)

		var foundReorder bool
		for _, log := range logs {
			if log.Action == domain.AuditActionReorder {
				foundReorder = true
				var metadata map[string]interface{}
				json.Unmarshal(log.Metadata, &metadata)
				assert.Equal(t, productionEnv.ID.String(), metadata["environmentId"])
			}
		}
		assert.True(t, foundReorder, "Reorder audit log not found")
	})

	t.Run("Segment Update Auditing", func(t *testing.T) {
		// 1. Create Segment
		body, _ := json.Marshal(map[string]interface{}{
			"name":        "Beta Users",
			"key":         "beta-users",
			"description": "Initial description",
		})
		req, _ := http.NewRequest("POST", server.URL+"/api/v1/projects/"+project.ID.String()+"/segments", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, _ := http.DefaultClient.Do(req)
		var segment domain.Segment
		json.NewDecoder(resp.Body).Decode(&segment)

		// 2. Update Segment (Name and description)
		updateBody, _ := json.Marshal(map[string]interface{}{
			"name":        "Beta Users V2",
			"description": "Updated description",
		})
		reqUpdate, _ := http.NewRequest("PUT", server.URL+"/api/v1/segments/"+segment.ID.String(), bytes.NewReader(updateBody))
		reqUpdate.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(reqUpdate)

		// 3. Verify Audit logs
		logs := getAuditLogs(domain.AuditEntitySegment, segment.ID)

		var foundUpdate bool
		for _, log := range logs {
			if log.Action == domain.AuditActionUpdate {
				foundUpdate = true
				var changes domain.AuditChanges
				json.Unmarshal(log.Changes, &changes)

				var foundName, foundDesc bool
				for _, c := range changes {
					if c.Field == "name" {
						foundName = true
						assert.Equal(t, "Beta Users V2", c.NewValue)
					}
					if c.Field == "description" {
						foundDesc = true
						assert.Equal(t, "Updated description", c.NewValue)
					}
				}
				assert.True(t, foundName)
				assert.True(t, foundDesc)
			}
		}
		assert.True(t, foundUpdate, "Segment update audit log not found")
	})
}
