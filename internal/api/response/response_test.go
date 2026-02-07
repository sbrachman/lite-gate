package response

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/litegate/lite-gate/internal/domain"
)

func TestJSON(t *testing.T) {
	tests := []struct {
		name           string
		status         int
		data           interface{}
		wantStatus     int
		wantHeader     string
		wantBodyEmpty  bool
		validateBody   func(t *testing.T, body string)
	}{
		{
			name:       "success with 200 status",
			status:     http.StatusOK,
			data:       map[string]string{"message": "success"},
			wantStatus: http.StatusOK,
			wantHeader: "application/json",
			validateBody: func(t *testing.T, body string) {
				var result map[string]string
				if err := json.Unmarshal([]byte(body), &result); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if result["message"] != "success" {
					t.Errorf("expected message 'success', got '%s'", result["message"])
				}
			},
		},
		{
			name:       "success with 201 status",
			status:     http.StatusCreated,
			data:       map[string]interface{}{"id": 123, "name": "test"},
			wantStatus: http.StatusCreated,
			wantHeader: "application/json",
			validateBody: func(t *testing.T, body string) {
				var result map[string]interface{}
				if err := json.Unmarshal([]byte(body), &result); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if result["id"].(float64) != 123 {
					t.Errorf("expected id 123, got %v", result["id"])
				}
				if result["name"] != "test" {
					t.Errorf("expected name 'test', got '%s'", result["name"])
				}
			},
		},
		{
			name:          "nil data",
			status:        http.StatusNoContent,
			data:          nil,
			wantStatus:    http.StatusNoContent,
			wantHeader:    "application/json",
			wantBodyEmpty: true,
		},
		{
			name:       "nested data structure",
			status:     http.StatusOK,
			data:       map[string]interface{}{"user": map[string]string{"email": "test@example.com"}},
			wantStatus: http.StatusOK,
			wantHeader: "application/json",
			validateBody: func(t *testing.T, body string) {
				var result map[string]interface{}
				if err := json.Unmarshal([]byte(body), &result); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				user := result["user"].(map[string]interface{})
				if user["email"] != "test@example.com" {
					t.Errorf("expected email 'test@example.com', got '%s'", user["email"])
				}
			},
		},
		{
			name:       "array data",
			status:     http.StatusOK,
			data:       []string{"item1", "item2", "item3"},
			wantStatus: http.StatusOK,
			wantHeader: "application/json",
			validateBody: func(t *testing.T, body string) {
				var result []string
				if err := json.Unmarshal([]byte(body), &result); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if len(result) != 3 {
					t.Errorf("expected 3 items, got %d", len(result))
				}
				if result[0] != "item1" {
					t.Errorf("expected first item 'item1', got '%s'", result[0])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			JSON(w, tt.status, tt.data)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}

			contentType := w.Header().Get("Content-Type")
			if contentType != tt.wantHeader {
				t.Errorf("expected Content-Type '%s', got '%s'", tt.wantHeader, contentType)
			}

			body := w.Body.String()
			if tt.wantBodyEmpty {
				if body != "" {
					t.Errorf("expected empty body, got '%s'", body)
				}
			} else if tt.validateBody != nil {
				tt.validateBody(t, body)
			}
		})
	}
}

func TestError(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		wantStatus   int
		wantMessage  string
	}{
		{
			name:        "domain.ErrNotFound",
			err:         domain.ErrNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "Not found",
		},
		{
			name:        "domain.ErrAlreadyExists",
			err:         domain.ErrAlreadyExists,
			wantStatus:  http.StatusConflict,
			wantMessage: "already exists",
		},
		{
			name:        "domain.ErrEmailAlreadyExists",
			err:         domain.ErrEmailAlreadyExists,
			wantStatus:  http.StatusConflict,
			wantMessage: "email already exists",
		},
		{
			name:        "domain.ErrUnauthorized",
			err:         domain.ErrUnauthorized,
			wantStatus:  http.StatusUnauthorized,
			wantMessage: "unauthorized",
		},
		{
			name:        "domain.ErrInvalidCredentials",
			err:         domain.ErrInvalidCredentials,
			wantStatus:  http.StatusUnauthorized,
			wantMessage: "invalid email or password",
		},
		{
			name:        "domain.ErrForbidden",
			err:         domain.ErrForbidden,
			wantStatus:  http.StatusForbidden,
			wantMessage: "forbidden",
		},
		{
			name:        "domain.ErrInsufficientPermission",
			err:         domain.ErrInsufficientPermission,
			wantStatus:  http.StatusForbidden,
			wantMessage: "insufficient permissions",
		},
		{
			name:        "domain.ErrInvalidInput",
			err:         domain.ErrInvalidInput,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid input",
		},
		{
			name:        "domain.ErrNameRequired",
			err:         domain.ErrNameRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "name is required",
		},
		{
			name:        "domain.ErrKeyRequired",
			err:         domain.ErrKeyRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "key is required",
		},
		{
			name:        "domain.ErrInvalidKey",
			err:         domain.ErrInvalidKey,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "key must contain only lowercase letters, numbers, and hyphens",
		},
		{
			name:        "domain.ErrFlagTypeRequired",
			err:         domain.ErrFlagTypeRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "flag type is required",
		},
		{
			name:        "domain.ErrInvalidFlagType",
			err:         domain.ErrInvalidFlagType,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid flag type",
		},
		{
			name:        "domain.ErrConditionRequired",
			err:         domain.ErrConditionRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "condition is required",
		},
		{
			name:        "domain.ErrInvalidRolloutPercent",
			err:         domain.ErrInvalidRolloutPercent,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "rollout percent must be between 0 and 100",
		},
		{
			name:        "domain.ErrInvalidCondition",
			err:         domain.ErrInvalidCondition,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid condition expression",
		},
		{
			name:        "domain.ErrWeakPassword",
			err:         domain.ErrWeakPassword,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "password is too weak",
		},
		{
			name:        "domain.ErrCannotRemoveLastOwner",
			err:         domain.ErrCannotRemoveLastOwner,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "cannot remove the last owner of an organization",
		},
		{
			name:        "domain.ErrNotOrganizationMember",
			err:         domain.ErrNotOrganizationMember,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "not a member of this organization",
		},
		{
			name:        "domain.ErrOrganizationRequired",
			err:         domain.ErrOrganizationRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "organization is required",
		},
		{
			name:        "domain.ErrFlagIDRequired",
			err:         domain.ErrFlagIDRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "flag ID is required",
		},
		{
			name:        "domain.ErrEnvironmentIDRequired",
			err:         domain.ErrEnvironmentIDRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "environment ID is required",
		},
		{
			name:        "domain.ErrInvalidChangeType",
			err:         domain.ErrInvalidChangeType,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid change type",
		},
		{
			name:        "domain.ErrScheduledTimeInPast",
			err:         domain.ErrScheduledTimeInPast,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "scheduled time must be in the future",
		},
		{
			name:        "domain.ErrWebhookURLRequired",
			err:         domain.ErrWebhookURLRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "webhook URL is required",
		},
		{
			name:        "domain.ErrWebhookEventsRequired",
			err:         domain.ErrWebhookEventsRequired,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "at least one webhook event is required",
		},
		{
			name:        "unknown error",
			err:         errors.New("something went wrong"),
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "Internal server error",
		},
		{
			name:        "wrapped domain error - NotFound",
			err:         errors.Join(errors.New("context"), domain.ErrNotFound),
			wantStatus:  http.StatusNotFound,
			wantMessage: "Not found",
		},
		{
			name:        "wrapped domain error - Unauthorized",
			err:         errors.Join(errors.New("auth failed"), domain.ErrInvalidCredentials),
			wantStatus:  http.StatusUnauthorized,
			wantMessage: "invalid email or password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			Error(w, tt.err)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}

			contentType := w.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("expected Content-Type 'application/json', got '%s'", contentType)
			}

			var result map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatalf("failed to unmarshal response: %v", err)
			}

			if !strings.Contains(result["error"], tt.wantMessage) {
				t.Errorf("expected error message to contain '%s', got '%s'", tt.wantMessage, result["error"])
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	tests := []struct {
		name        string
		message     string
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "simple validation error",
			message:     "invalid email format",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid email format",
		},
		{
			name:        "complex validation error",
			message:     "field 'username' must be at least 3 characters",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "field 'username' must be at least 3 characters",
		},
		{
			name:        "empty message",
			message:     "",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ValidationError(w, tt.message)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}

			contentType := w.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("expected Content-Type 'application/json', got '%s'", contentType)
			}

			var result map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatalf("failed to unmarshal response: %v", err)
			}

			if result["error"] != tt.wantMessage {
				t.Errorf("expected error message '%s', got '%s'", tt.wantMessage, result["error"])
			}
		})
	}
}

func TestDecodeJSON(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		target    interface{}
		wantErr   bool
		validate  func(t *testing.T, v interface{})
	}{
		{
			name:    "valid JSON object",
			body:    `{"name":"test","age":25}`,
			target:  &map[string]interface{}{},
			wantErr: false,
			validate: func(t *testing.T, v interface{}) {
				m := v.(*map[string]interface{})
				if (*m)["name"] != "test" {
					t.Errorf("expected name 'test', got '%v'", (*m)["name"])
				}
				if (*m)["age"].(float64) != 25 {
					t.Errorf("expected age 25, got %v", (*m)["age"])
				}
			},
		},
		{
			name:    "valid JSON array",
			body:    `["item1","item2","item3"]`,
			target:  &[]string{},
			wantErr: false,
			validate: func(t *testing.T, v interface{}) {
				arr := v.(*[]string)
				if len(*arr) != 3 {
					t.Errorf("expected 3 items, got %d", len(*arr))
				}
				if (*arr)[0] != "item1" {
					t.Errorf("expected first item 'item1', got '%s'", (*arr)[0])
				}
			},
		},
		{
			name: "valid JSON struct",
			body: `{"name":"John","email":"john@example.com"}`,
			target: &struct {
				Name  string `json:"name"`
				Email string `json:"email"`
			}{},
			wantErr: false,
			validate: func(t *testing.T, v interface{}) {
				s := v.(*struct {
					Name  string `json:"name"`
					Email string `json:"email"`
				})
				if s.Name != "John" {
					t.Errorf("expected name 'John', got '%s'", s.Name)
				}
				if s.Email != "john@example.com" {
					t.Errorf("expected email 'john@example.com', got '%s'", s.Email)
				}
			},
		},
		{
			name:    "invalid JSON - malformed",
			body:    `{"name":"test"`,
			target:  &map[string]interface{}{},
			wantErr: true,
		},
		{
			name:    "invalid JSON - wrong type",
			body:    `{"name":"test"}`,
			target:  &[]string{},
			wantErr: true,
		},
		{
			name:    "empty body",
			body:    ``,
			target:  &map[string]interface{}{},
			wantErr: true,
		},
		{
			name:    "valid nested JSON",
			body:    `{"user":{"name":"test","details":{"age":30}}}`,
			target:  &map[string]interface{}{},
			wantErr: false,
			validate: func(t *testing.T, v interface{}) {
				m := v.(*map[string]interface{})
				user := (*m)["user"].(map[string]interface{})
				if user["name"] != "test" {
					t.Errorf("expected name 'test', got '%v'", user["name"])
				}
				details := user["details"].(map[string]interface{})
				if details["age"].(float64) != 30 {
					t.Errorf("expected age 30, got %v", details["age"])
				}
			},
		},
		{
			name:    "valid JSON with null values",
			body:    `{"name":"test","email":null}`,
			target:  &map[string]interface{}{},
			wantErr: false,
			validate: func(t *testing.T, v interface{}) {
				m := v.(*map[string]interface{})
				if (*m)["name"] != "test" {
					t.Errorf("expected name 'test', got '%v'", (*m)["name"])
				}
				if (*m)["email"] != nil {
					t.Errorf("expected email to be nil, got '%v'", (*m)["email"])
				}
			},
		},
		{
			name:    "valid JSON with numbers",
			body:    `{"count":42,"price":19.99,"negative":-5}`,
			target:  &map[string]interface{}{},
			wantErr: false,
			validate: func(t *testing.T, v interface{}) {
				m := v.(*map[string]interface{})
				if (*m)["count"].(float64) != 42 {
					t.Errorf("expected count 42, got %v", (*m)["count"])
				}
				if (*m)["price"].(float64) != 19.99 {
					t.Errorf("expected price 19.99, got %v", (*m)["price"])
				}
				if (*m)["negative"].(float64) != -5 {
					t.Errorf("expected negative -5, got %v", (*m)["negative"])
				}
			},
		},
		{
			name:    "valid JSON with boolean",
			body:    `{"active":true,"deleted":false}`,
			target:  &map[string]interface{}{},
			wantErr: false,
			validate: func(t *testing.T, v interface{}) {
				m := v.(*map[string]interface{})
				if (*m)["active"].(bool) != true {
					t.Errorf("expected active to be true, got %v", (*m)["active"])
				}
				if (*m)["deleted"].(bool) != false {
					t.Errorf("expected deleted to be false, got %v", (*m)["deleted"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")

			err := DecodeJSON(req, tt.target)

			if tt.wantErr && err == nil {
				t.Error("expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, tt.target)
			}
		})
	}
}
