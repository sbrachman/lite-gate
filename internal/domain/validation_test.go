package domain

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateFlagInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateFlagInput
		wantErr error
	}{
		{
			name: "Valid input",
			input: CreateFlagInput{
				Name: "Test Flag",
				Key:  "test-flag",
				Type: FlagTypeBoolean,
			},
			wantErr: nil,
		},
		{
			name: "Missing name",
			input: CreateFlagInput{
				Key:  "test-flag",
				Type: FlagTypeBoolean,
			},
			wantErr: ErrNameRequired,
		},
		{
			name: "Missing key",
			input: CreateFlagInput{
				Name: "Test Flag",
				Type: FlagTypeBoolean,
			},
			wantErr: ErrKeyRequired,
		},
		{
			name: "Invalid key format",
			input: CreateFlagInput{
				Name: "Test Flag",
				Key:  "Test Flag", // spaces not allowed
				Type: FlagTypeBoolean,
			},
			wantErr: ErrInvalidKey,
		},
		{
			name: "Missing type",
			input: CreateFlagInput{
				Name: "Test Flag",
				Key:  "test-flag",
			},
			wantErr: ErrFlagTypeRequired,
		},
		{
			name: "Invalid type",
			input: CreateFlagInput{
				Name: "Test Flag",
				Key:  "test-flag",
				Type: "invalid",
			},
			wantErr: ErrInvalidFlagType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestCreateRuleInput_Validate(t *testing.T) {
	p101 := 101
	pMinus1 := -1
	p50 := 50

	tests := []struct {
		name    string
		input   CreateRuleInput
		wantErr error
	}{
		{
			name: "Valid input",
			input: CreateRuleInput{
				Condition: "true",
			},
			wantErr: nil,
		},
		{
			name: "Valid rollout",
			input: CreateRuleInput{
				Condition:      "true",
				RolloutPercent: &p50,
			},
			wantErr: nil,
		},
		{
			name: "Missing condition",
			input: CreateRuleInput{
				Condition: "",
			},
			wantErr: ErrConditionRequired,
		},
		{
			name: "Valid segment-only rule (empty condition with segments)",
			input: CreateRuleInput{
				Condition:  "",
				SegmentIDs: []uuid.UUID{mustParseUUID("11111111-1111-1111-1111-111111111111")},
			},
			wantErr: nil,
		},
		{
			name: "Rollout > 100",
			input: CreateRuleInput{
				Condition:      "true",
				RolloutPercent: &p101,
			},
			wantErr: ErrInvalidRolloutPercent,
		},
		{
			name: "Rollout < 0",
			input: CreateRuleInput{
				Condition:      "true",
				RolloutPercent: &pMinus1,
			},
			wantErr: ErrInvalidRolloutPercent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestEnvironment_KeyGeneration(t *testing.T) {
	envKey := "prod"

	sdkKey := GenerateSDKKey(envKey)
	assert.True(t, strings.HasPrefix(sdkKey, "sdk_prod_"), "SDK Key should start with sdk_prod_")
	assert.Len(t, sdkKey, len("sdk_prod_")+48, "SDK Key should provide 24 random bytes hex encoded (48 chars)")

	clientKey := GenerateClientKey(envKey)
	assert.True(t, strings.HasPrefix(clientKey, "pk_prod_"), "Client Key should start with pk_prod_")
	assert.Len(t, clientKey, len("pk_prod_")+48, "Client Key should provide 24 random bytes hex encoded (48 chars)")
}

func TestFlagType_UnmarshalJSON(t *testing.T) {
	// Simple test to verify FlagType is treated as string in JSON
	ft := FlagTypeBoolean
	bytes, err := json.Marshal(ft)
	assert.NoError(t, err)
	assert.Equal(t, `"boolean"`, string(bytes))
}

func TestCreateWebhookInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateWebhookInput
		wantErr error
	}{
		{
			name: "valid input",
			input: CreateWebhookInput{
				Name:   "Test Webhook",
				URL:    "https://example.com/webhook",
				Events: []WebhookEventType{WebhookEventFlagCreated},
			},
			wantErr: nil,
		},
		{
			name: "missing name",
			input: CreateWebhookInput{
				URL:    "https://example.com/webhook",
				Events: []WebhookEventType{WebhookEventFlagCreated},
			},
			wantErr: ErrNameRequired,
		},
		{
			name: "missing URL",
			input: CreateWebhookInput{
				Name:   "Test Webhook",
				Events: []WebhookEventType{WebhookEventFlagCreated},
			},
			wantErr: ErrWebhookURLRequired,
		},
		{
			name: "empty events",
			input: CreateWebhookInput{
				Name:   "Test Webhook",
				URL:    "https://example.com/webhook",
				Events: []WebhookEventType{},
			},
			wantErr: ErrWebhookEventsRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestAllWebhookEvents(t *testing.T) {
	events := AllWebhookEvents()
	assert.NotEmpty(t, events)
	assert.Contains(t, events, WebhookEventFlagCreated)
	assert.Contains(t, events, WebhookEventFlagToggled)
}

func TestCreateScheduledChangeInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateScheduledChangeInput
		wantErr error
	}{
		{
			name: "valid enable change",
			input: CreateScheduledChangeInput{
				FlagID:        mustParseUUID("11111111-1111-1111-1111-111111111111"),
				EnvironmentID: mustParseUUID("22222222-2222-2222-2222-222222222222"),
				ChangeType:    ScheduledChangeEnable,
				ScheduledAt:   futureTime(),
			},
			wantErr: nil,
		},
		{
			name: "missing flag ID",
			input: CreateScheduledChangeInput{
				EnvironmentID: mustParseUUID("22222222-2222-2222-2222-222222222222"),
				ChangeType:    ScheduledChangeEnable,
				ScheduledAt:   futureTime(),
			},
			wantErr: ErrFlagIDRequired,
		},
		{
			name: "missing environment ID",
			input: CreateScheduledChangeInput{
				FlagID:      mustParseUUID("11111111-1111-1111-1111-111111111111"),
				ChangeType:  ScheduledChangeEnable,
				ScheduledAt: futureTime(),
			},
			wantErr: ErrEnvironmentIDRequired,
		},
		{
			name: "invalid change type",
			input: CreateScheduledChangeInput{
				FlagID:        mustParseUUID("11111111-1111-1111-1111-111111111111"),
				EnvironmentID: mustParseUUID("22222222-2222-2222-2222-222222222222"),
				ChangeType:    "invalid",
				ScheduledAt:   futureTime(),
			},
			wantErr: ErrInvalidChangeType,
		},
		{
			name: "scheduled time in past",
			input: CreateScheduledChangeInput{
				FlagID:        mustParseUUID("11111111-1111-1111-1111-111111111111"),
				EnvironmentID: mustParseUUID("22222222-2222-2222-2222-222222222222"),
				ChangeType:    ScheduledChangeEnable,
				ScheduledAt:   pastTime(),
			},
			wantErr: ErrScheduledTimeInPast,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func mustParseUUID(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
}

func futureTime() time.Time {
	return time.Now().Add(time.Hour)
}

func pastTime() time.Time {
	return time.Now().Add(-time.Hour)
}

func TestCreateOrganizationInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateOrganizationInput
		wantErr bool
	}{
		{
			name: "valid input",
			input: CreateOrganizationInput{
				Name: "Test Org",
				Slug: "test-org",
			},
			wantErr: false,
		},
		{
			name: "missing name",
			input: CreateOrganizationInput{
				Slug: "test-org",
			},
			wantErr: true,
		},
		{
			name: "invalid slug",
			input: CreateOrganizationInput{
				Name: "Test Org",
				Slug: "Test Org",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCreateProjectInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateProjectInput
		wantErr error
	}{
		{
			name: "valid input",
			input: CreateProjectInput{
				Name: "Test Project",
				Key:  "test-proj",
			},
			wantErr: nil,
		},
		{
			name: "missing key",
			input: CreateProjectInput{
				Name: "Test Project",
			},
			wantErr: ErrKeyRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestCreateEnvironmentInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateEnvironmentInput
		wantErr error
	}{
		{
			name: "valid input",
			input: CreateEnvironmentInput{
				Name: "Production",
				Key:  "prod",
			},
			wantErr: nil,
		},
		{
			name: "missing key",
			input: CreateEnvironmentInput{
				Name: "Production",
			},
			wantErr: ErrKeyRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestCreateSegmentInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateSegmentInput
		wantErr error
	}{
		{
			name: "valid input",
			input: CreateSegmentInput{
				Name: "Beta Users",
				Key:  "beta-users",
			},
			wantErr: nil,
		},
		{
			name: "invalid key",
			input: CreateSegmentInput{
				Name: "Beta Users",
				Key:  "Beta Users",
			},
			wantErr: ErrInvalidKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}
