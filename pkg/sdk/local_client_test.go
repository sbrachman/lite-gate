package sdk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestLocalClient_Evaluation(t *testing.T) {
	// Setup mock server
	envID := uuid.New()
	flagID := uuid.New()
	variationID := uuid.New()

	mockResponse := []FlagDefinition{
		{
			FlagWithEnvironment: domain.FlagWithEnvironment{
				Flag: domain.Flag{
					ID:           flagID,
					Key:          "test-local-flag",
					DefaultValue: false,
					Variations: []domain.Variation{
						{ID: variationID, Value: true},
					},
					HashingAttribute: "email",
				},
				Environments: map[string]domain.FlagEnvironment{
					envID.String(): {Enabled: true},
				},
			},
			Rules: []domain.Rule{
				{
					ID:          uuid.New(),
					FlagID:      flagID,
					Condition:   `user.email endswith "@example.com"`,
					VariationID: variationID,
					Priority:    1,
				},
			},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/sdk/v1/definitions", r.URL.Path)
		assert.Equal(t, "sdk_test_key", r.Header.Get("X-SDK-Key"))

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	// Initialize client
	client, err := NewLocalClient("sdk_test_key",
		WithBaseURL(server.URL),
		WithRefreshInterval(100*time.Millisecond),
	)
	assert.NoError(t, err)

	// Test Case 1: Match
	ctx := NewContext("user-1").WithAttributes(map[string]interface{}{
		"email": "test@example.com",
	})

	val := client.BoolValue(context.Background(), "test-local-flag", false, ctx)
	assert.True(t, val, "Expected flag to true for matching email")

	// Test Case 2: No Match
	ctxNoMatch := NewContext("user-2").WithAttributes(map[string]interface{}{
		"email": "test@other.com",
	})

	valNoMatch := client.BoolValue(context.Background(), "test-local-flag", false, ctxNoMatch)
	assert.False(t, valNoMatch, "Expected flag to be false for non-matching email")
}
