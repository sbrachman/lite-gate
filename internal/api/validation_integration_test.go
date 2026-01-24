package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/litegate/lite-gate/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidationIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	// 1. Setup: Register and get token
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
	token := register("Dev", "dev@example.com")

	authHeaders := func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
	}

	// 2. Validate using Method-Call Syntax
	t.Run("Validate Method-Call Syntax", func(t *testing.T) {
		conditions := []string{
			`user.email.endsWith("@example.com")`,
			`user.name.startsWith("John")`,
			`user.role.upper() == "ADMIN"`,
			`user.email.endsWith("@example.com") AND user.age >= 18 OR user.role.upper() == "ADMIN"`,
		}

		for _, cond := range conditions {
			body, _ := json.Marshal(map[string]string{
				"condition": cond,
			})
			req, _ := http.NewRequest("POST", server.URL+"/api/v1/rules/validate", bytes.NewReader(body))
			authHeaders(req)

			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)

			assert.True(t, result["valid"].(bool), "Condition failed validation: %s. Error: %v", cond, result["error"])
		}
	})
}
