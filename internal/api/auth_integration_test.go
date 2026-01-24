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

func TestAuthIntegration(t *testing.T) {
	repos := GetTestDB(t)
	cfg := &config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}
	router := NewRouter(cfg, repos)
	server := httptest.NewServer(router)
	defer server.Close()

	t.Run("Register New User", func(t *testing.T) {
		// 1. Register
		body := map[string]string{
			"email":    "test@example.com",
			"password": "Password123!",
			"name":     "Test User",
		}
		jsonBody, _ := json.Marshal(body)

		resp, err := http.Post(server.URL+"/auth/register", "application/json", bytes.NewReader(jsonBody))
		require.NoError(t, err)
		defer resp.Body.Close()

		// 2. Verify Response
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var authResp struct {
			Token string      `json:"token"`
			User  domain.User `json:"user"`
		}
		err = json.NewDecoder(resp.Body).Decode(&authResp)
		require.NoError(t, err)

		assert.NotEmpty(t, authResp.Token)
		assert.Equal(t, body["email"], authResp.User.Email)
		assert.Equal(t, body["name"], authResp.User.Name)

		// 3. Verify Only One Organization (Personal)
		req, _ := http.NewRequest("GET", server.URL+"/api/v1/organizations", nil)
		req.Header.Set("Authorization", "Bearer "+authResp.Token)

		orgResp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer orgResp.Body.Close()

		assert.Equal(t, http.StatusOK, orgResp.StatusCode)

		var orgs []domain.Organization
		err = json.NewDecoder(orgResp.Body).Decode(&orgs)
		require.NoError(t, err)

		require.Len(t, orgs, 1)
		assert.True(t, orgs[0].IsPersonal)
		assert.Equal(t, "Test User's Organization", orgs[0].Name)
	})
}
