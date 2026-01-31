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

	sdkKey, err := GenerateSDKKey(envKey)
	assert.NoError(t, err)
	assert.True(t, strings.HasPrefix(sdkKey.Raw, "sdk_prod_"), "SDK Key should start with sdk_prod_")
	assert.Len(t, sdkKey.Raw, len("sdk_prod_")+48, "SDK Key should provide 24 random bytes hex encoded (48 chars)")
	assert.Len(t, sdkKey.Hashed, 64, "SDK Key hash should be 64 chars (SHA-256 hex)")

	clientKey, err := GenerateClientKey(envKey)
	assert.NoError(t, err)
	assert.True(t, strings.HasPrefix(clientKey.Raw, "pk_prod_"), "Client Key should start with pk_prod_")
	assert.Len(t, clientKey.Raw, len("pk_prod_")+48, "Client Key should provide 24 random bytes hex encoded (48 chars)")
	assert.Len(t, clientKey.Hashed, 64, "Client Key hash should be 64 chars (SHA-256 hex)")

	// Verify hashing is deterministic
	assert.Equal(t, HashSDKKey(sdkKey.Raw), sdkKey.Hashed)
	assert.Equal(t, HashSDKKey(clientKey.Raw), clientKey.Hashed)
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

func TestSDKEvaluationEvent_Validate(t *testing.T) {
	validTimestamp := time.Now()

	tests := []struct {
		name    string
		event   SDKEvaluationEvent
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid event",
			event: SDKEvaluationEvent{
				FlagKey:   "my-flag",
				UserKey:   "user-123",
				Variation: "true",
				Reason:    "rule_match",
				Timestamp: validTimestamp,
			},
			wantErr: false,
		},
		{
			name: "missing flag key",
			event: SDKEvaluationEvent{
				UserKey:   "user-123",
				Variation: "true",
				Timestamp: validTimestamp,
			},
			wantErr: true,
			errMsg:  "flagKey is required",
		},
		{
			name: "flag key too long",
			event: SDKEvaluationEvent{
				FlagKey:   strings.Repeat("a", 256),
				UserKey:   "user-123",
				Variation: "true",
				Timestamp: validTimestamp,
			},
			wantErr: true,
			errMsg:  "flagKey exceeds maximum length",
		},
		{
			name: "user key too long",
			event: SDKEvaluationEvent{
				FlagKey:   "my-flag",
				UserKey:   strings.Repeat("a", 256),
				Variation: "true",
				Timestamp: validTimestamp,
			},
			wantErr: true,
			errMsg:  "userKey exceeds maximum length",
		},
		{
			name: "variation too long",
			event: SDKEvaluationEvent{
				FlagKey:   "my-flag",
				UserKey:   "user-123",
				Variation: strings.Repeat("a", 1001),
				Timestamp: validTimestamp,
			},
			wantErr: true,
			errMsg:  "variation exceeds maximum length",
		},
		{
			name: "reason too long",
			event: SDKEvaluationEvent{
				FlagKey:   "my-flag",
				UserKey:   "user-123",
				Variation: "true",
				Reason:    strings.Repeat("a", 101),
				Timestamp: validTimestamp,
			},
			wantErr: true,
			errMsg:  "reason exceeds maximum length",
		},
		{
			name: "timestamp too old",
			event: SDKEvaluationEvent{
				FlagKey:   "my-flag",
				UserKey:   "user-123",
				Variation: "true",
				Timestamp: time.Now().Add(-8 * 24 * time.Hour), // 8 days ago
			},
			wantErr: true,
			errMsg:  "timestamp is too old",
		},
		{
			name: "timestamp too far in future",
			event: SDKEvaluationEvent{
				FlagKey:   "my-flag",
				UserKey:   "user-123",
				Variation: "true",
				Timestamp: time.Now().Add(2 * time.Hour), // 2 hours in future
			},
			wantErr: true,
			errMsg:  "timestamp is too far in the future",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.event.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSDKEventBatch_Validate(t *testing.T) {
	validTimestamp := time.Now()

	tests := []struct {
		name    string
		batch   SDKEventBatch
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid batch",
			batch: SDKEventBatch{
				Events: []SDKEvaluationEvent{
					{FlagKey: "flag-1", Variation: "true", Timestamp: validTimestamp},
					{FlagKey: "flag-2", Variation: "false", Timestamp: validTimestamp},
				},
			},
			wantErr: false,
		},
		{
			name: "empty batch",
			batch: SDKEventBatch{
				Events: []SDKEvaluationEvent{},
			},
			wantErr: false,
		},
		{
			name: "batch with invalid event",
			batch: SDKEventBatch{
				Events: []SDKEvaluationEvent{
					{FlagKey: "flag-1", Variation: "true", Timestamp: validTimestamp},
					{FlagKey: "", Variation: "false", Timestamp: validTimestamp}, // invalid - missing flag key
				},
			},
			wantErr: true,
			errMsg:  "event 1:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.batch.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
