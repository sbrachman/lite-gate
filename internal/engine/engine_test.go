package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEngine_EvaluateBool(t *testing.T) {
	e := New()

	tests := []struct {
		name       string
		expression string
		attributes map[string]interface{}
		want       bool
		wantErr    bool
	}{
		{
			name:       "Simple true",
			expression: "true",
			attributes: nil,
			want:       true,
		},
		{
			name:       "Simple false",
			expression: "false",
			attributes: nil,
			want:       false,
		},
		{
			name:       "Equality check",
			expression: "user.role == 'admin'",
			attributes: map[string]interface{}{
				"user": map[string]interface{}{"role": "admin"},
			},
			want: true,
		},
		{
			name:       "Equality check fail",
			expression: "user.role == 'admin'",
			attributes: map[string]interface{}{
				"user": map[string]interface{}{"role": "guest"},
			},
			want: false,
		},
		{
			name:       "Numeric comparison",
			expression: "user.age >= 18",
			attributes: map[string]interface{}{
				"user": map[string]interface{}{"age": 20},
			},
			want: true,
		},
		{
			name:       "Complex logic",
			expression: "(user.role == 'admin' || user.role == 'editor') && user.age > 20",
			attributes: map[string]interface{}{
				"user": map[string]interface{}{"role": "admin", "age": 25},
			},
			want: true,
		},
		{
			name:       "Nested property",
			expression: "tenant.settings.beta == true",
			attributes: map[string]interface{}{
				"tenant": map[string]interface{}{
					"settings": map[string]interface{}{"beta": true},
				},
			},
			want: true,
		},
		{
			name:       "String contains",
			expression: "user.email contains '@example.com'",
			attributes: map[string]interface{}{
				"user": map[string]interface{}{"email": "test@example.com"},
			},
			want: true,
		},
		{
			name:       "Invalid syntax",
			expression: "user.role ==",
			attributes: nil,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := e.Evaluate(tt.expression, tt.attributes)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestEngine_EvaluateValue(t *testing.T) {
	e := New()

	tests := []struct {
		name       string
		expression string
		attributes map[string]interface{}
		want       interface{}
		wantErr    bool
	}{
		{
			name:       "Return string",
			expression: "user.name",
			attributes: map[string]interface{}{
				"user": map[string]interface{}{"name": "Alice"},
			},
			want: "Alice",
		},
		{
			name:       "Return number",
			expression: "user.age",
			attributes: map[string]interface{}{
				"user": map[string]interface{}{"age": 30},
			},
			want: 30, // Note: JSON unmarshal usually uses float64, but simplistic evaluator might preserve int if hardcoded in test
		},
		{
			name:       "Return nested value",
			expression: "tenant.plan",
			attributes: map[string]interface{}{
				"tenant": map[string]interface{}{"plan": "enterprise"},
			},
			want: "enterprise",
		},
		{
			name:       "Missing value", // Should error or return nil depending on implementation
			expression: "user.missing",
			attributes: map[string]interface{}{"user": map[string]interface{}{}},
			want:       nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := e.EvaluateValue(tt.expression, tt.attributes)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.want != nil {
					assert.Equal(t, tt.want, got)
				}
			}
		})
	}
}

func TestEngine_Caching(t *testing.T) {
	e := New()
	expr := "user.role == 'admin'"

	// First call - parse
	_, err := e.Evaluate(expr, nil)
	assert.NoError(t, err)

	assert.Equal(t, 1, e.CacheSize(), "Cache should have 1 item")

	// Second call - should use cache
	_, err = e.Evaluate(expr, nil)
	assert.NoError(t, err)

	assert.Equal(t, 1, e.CacheSize(), "Cache should still have 1 item")

	e.ClearCache()
	assert.Equal(t, 0, e.CacheSize(), "Cache should be empty after clear")
}
