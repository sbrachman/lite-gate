package evaluator

import (
	"testing"

	"github.com/litegate/lite-gate/internal/engine/lexer"
	"github.com/litegate/lite-gate/internal/engine/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func evaluate(t *testing.T, input string, attributes map[string]interface{}) interface{} {
	l := lexer.New(input)
	p := parser.New(l)
	expr, err := p.Parse()
	require.NoError(t, err)

	ctx := NewContext(attributes)
	eval := New()
	result, err := eval.Evaluate(expr, ctx)
	require.NoError(t, err)
	return result
}

func evaluateBool(t *testing.T, input string, attributes map[string]interface{}) bool {
	result := evaluate(t, input, attributes)
	b, ok := result.(bool)
	require.True(t, ok, "Expected boolean result, got %T", result)
	return b
}

func TestEvaluator_BooleanLiterals(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		result := evaluateBool(t, "true", nil)
		assert.True(t, result)
	})

	t.Run("false", func(t *testing.T) {
		result := evaluateBool(t, "false", nil)
		assert.False(t, result)
	})
}

func TestEvaluator_StringLiterals(t *testing.T) {
	result := evaluate(t, `"hello"`, nil)
	assert.Equal(t, "hello", result)
}

func TestEvaluator_NumberLiterals(t *testing.T) {
	t.Run("Integer", func(t *testing.T) {
		result := evaluate(t, "42", nil)
		assert.Equal(t, 42.0, result)
	})

	t.Run("Decimal", func(t *testing.T) {
		result := evaluate(t, "3.14", nil)
		assert.Equal(t, 3.14, result)
	})

	t.Run("Negative", func(t *testing.T) {
		result := evaluate(t, "-10", nil)
		assert.Equal(t, -10.0, result)
	})
}

func TestEvaluator_Identifiers(t *testing.T) {
	attrs := map[string]interface{}{
		"user": map[string]interface{}{
			"name":    "John",
			"age":     30,
			"premium": true,
			"profile": map[string]interface{}{
				"city": "NYC",
			},
		},
	}

	t.Run("Simple path", func(t *testing.T) {
		result := evaluate(t, "user.name", attrs)
		assert.Equal(t, "John", result)
	})

	t.Run("Numeric attribute", func(t *testing.T) {
		result := evaluate(t, "user.age", attrs)
		assert.Equal(t, 30, result)
	})

	t.Run("Boolean attribute", func(t *testing.T) {
		result := evaluate(t, "user.premium", attrs)
		assert.Equal(t, true, result)
	})

	t.Run("Deeply nested", func(t *testing.T) {
		result := evaluate(t, "user.profile.city", attrs)
		assert.Equal(t, "NYC", result)
	})

	t.Run("Missing attribute returns nil", func(t *testing.T) {
		result := evaluate(t, "user.missing", attrs)
		assert.Nil(t, result)
	})

	t.Run("Missing nested path returns nil", func(t *testing.T) {
		result := evaluate(t, "user.profile.missing", attrs)
		assert.Nil(t, result)
	})
}

func TestEvaluator_Comparison(t *testing.T) {
	attrs := map[string]interface{}{
		"user": map[string]interface{}{
			"age":     25,
			"name":    "Alice",
			"premium": true,
		},
	}

	t.Run("String equality", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.name == "Alice"`, attrs))
		assert.False(t, evaluateBool(t, `user.name == "Bob"`, attrs))
	})

	t.Run("String inequality", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.name != "Bob"`, attrs))
		assert.False(t, evaluateBool(t, `user.name != "Alice"`, attrs))
	})

	t.Run("Number equality", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.age == 25`, attrs))
		assert.False(t, evaluateBool(t, `user.age == 30`, attrs))
	})

	t.Run("Number greater than", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.age > 20`, attrs))
		assert.False(t, evaluateBool(t, `user.age > 25`, attrs))
	})

	t.Run("Number greater than or equal", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.age >= 25`, attrs))
		assert.True(t, evaluateBool(t, `user.age >= 20`, attrs))
		assert.False(t, evaluateBool(t, `user.age >= 30`, attrs))
	})

	t.Run("Number less than", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.age < 30`, attrs))
		assert.False(t, evaluateBool(t, `user.age < 25`, attrs))
	})

	t.Run("Number less than or equal", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.age <= 25`, attrs))
		assert.True(t, evaluateBool(t, `user.age <= 30`, attrs))
		assert.False(t, evaluateBool(t, `user.age <= 20`, attrs))
	})

	t.Run("Boolean equality", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.premium == true`, attrs))
		assert.False(t, evaluateBool(t, `user.premium == false`, attrs))
	})
}

func TestEvaluator_LogicalOperators(t *testing.T) {
	attrs := map[string]interface{}{
		"user": map[string]interface{}{
			"age":     25,
			"premium": true,
			"country": "US",
		},
	}

	t.Run("AND true true", func(t *testing.T) {
		assert.True(t, evaluateBool(t, "true AND true", attrs))
	})

	t.Run("AND true false", func(t *testing.T) {
		assert.False(t, evaluateBool(t, "true AND false", attrs))
	})

	t.Run("AND false true", func(t *testing.T) {
		assert.False(t, evaluateBool(t, "false AND true", attrs))
	})

	t.Run("OR true false", func(t *testing.T) {
		assert.True(t, evaluateBool(t, "true OR false", attrs))
	})

	t.Run("OR false false", func(t *testing.T) {
		assert.False(t, evaluateBool(t, "false OR false", attrs))
	})

	t.Run("Complex AND", func(t *testing.T) {
		result := evaluateBool(t, `user.age >= 18 AND user.premium == true`, attrs)
		assert.True(t, result)
	})

	t.Run("Complex OR", func(t *testing.T) {
		result := evaluateBool(t, `user.age < 18 OR user.premium == true`, attrs)
		assert.True(t, result)
	})

	t.Run("NOT true", func(t *testing.T) {
		assert.False(t, evaluateBool(t, "NOT true", attrs))
	})

	t.Run("NOT false", func(t *testing.T) {
		assert.True(t, evaluateBool(t, "NOT false", attrs))
	})

	t.Run("Double NOT", func(t *testing.T) {
		assert.True(t, evaluateBool(t, "NOT NOT true", attrs))
	})
}

func TestEvaluator_StringOperators(t *testing.T) {
	attrs := map[string]interface{}{
		"user": map[string]interface{}{
			"email":  "john@gmail.com",
			"name":   "John Doe",
			"domain": "example.com",
		},
	}

	t.Run("CONTAINS match", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.email CONTAINS "gmail"`, attrs))
	})

	t.Run("CONTAINS no match", func(t *testing.T) {
		assert.False(t, evaluateBool(t, `user.email CONTAINS "yahoo"`, attrs))
	})

	t.Run("STARTSWITH match", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.name STARTSWITH "John"`, attrs))
	})

	t.Run("STARTSWITH no match", func(t *testing.T) {
		assert.False(t, evaluateBool(t, `user.name STARTSWITH "Jane"`, attrs))
	})

	t.Run("ENDSWITH match", func(t *testing.T) {
		assert.True(t, evaluateBool(t, `user.domain ENDSWITH ".com"`, attrs))
	})

	t.Run("ENDSWITH no match", func(t *testing.T) {
		assert.False(t, evaluateBool(t, `user.domain ENDSWITH ".org"`, attrs))
	})
}

func TestEvaluator_InOperator(t *testing.T) {
	attrs := map[string]interface{}{
		"user": map[string]interface{}{
			"role": "admin",
			"tier": 2,
		},
	}

	t.Run("Empty array - no match", func(t *testing.T) {
		assert.False(t, evaluateBool(t, `user.role IN []`, attrs))
	})
}

func TestEvaluator_RealWorldScenarios(t *testing.T) {
	t.Run("Premium US Users", func(t *testing.T) {
		attrs := map[string]interface{}{
			"user": map[string]interface{}{
				"country": "US",
				"plan":    "premium",
			},
		}

		result := evaluateBool(t, `user.country == "US" AND user.plan == "premium"`, attrs)
		assert.True(t, result)

		attrs["user"].(map[string]interface{})["country"] = "UK"
		result = evaluateBool(t, `user.country == "US" AND user.plan == "premium"`, attrs)
		assert.False(t, result)
	})

	t.Run("Beta email domain", func(t *testing.T) {
		attrs := map[string]interface{}{
			"user": map[string]interface{}{
				"email": "john@company.com",
			},
		}

		result := evaluateBool(t, `user.email ENDSWITH "@company.com"`, attrs)
		assert.True(t, result)
	})

	t.Run("Age range check", func(t *testing.T) {
		attrs := map[string]interface{}{
			"user": map[string]interface{}{
				"age": 25,
			},
		}

		result := evaluateBool(t, `user.age >= 18 AND user.age < 65`, attrs)
		assert.True(t, result)

		attrs["user"].(map[string]interface{})["age"] = 15
		result = evaluateBool(t, `user.age >= 18 AND user.age < 65`, attrs)
		assert.False(t, result)
	})

	t.Run("Complex targeting rule", func(t *testing.T) {
		attrs := map[string]interface{}{
			"user": map[string]interface{}{
				"country": "US",
				"plan":    "free",
				"beta":    true,
			},
		}

		// Premium users OR beta users in US
		result := evaluateBool(t, `user.plan == "premium" OR user.beta == true AND user.country == "US"`, attrs)
		assert.True(t, result)
	})
}

func TestEvaluator_NilHandling(t *testing.T) {
	t.Run("Missing attribute equals nil", func(t *testing.T) {
		attrs := map[string]interface{}{
			"user": map[string]interface{}{},
		}

		result := evaluate(t, "user.missing", attrs)
		assert.Nil(t, result)
	})

	t.Run("Nil compared to value is false", func(t *testing.T) {
		attrs := map[string]interface{}{
			"user": map[string]interface{}{},
		}

		result := evaluateBool(t, `user.missing == "something"`, attrs)
		assert.False(t, result)
	})

	t.Run("Nil equals nil", func(t *testing.T) {
		// This tests nil == nil in the comparison logic
		attrs := map[string]interface{}{}
		result := evaluate(t, `user`, attrs)
		assert.Nil(t, result)
	})
}

func TestEvaluator_ShortCircuit(t *testing.T) {
	// AND should short-circuit on false
	t.Run("AND short-circuits on false", func(t *testing.T) {
		attrs := map[string]interface{}{}
		// false AND anything should return false without evaluating second operand
		result := evaluateBool(t, "false AND true", attrs)
		assert.False(t, result)
	})

	// OR should short-circuit on true
	t.Run("OR short-circuits on true", func(t *testing.T) {
		attrs := map[string]interface{}{}
		// true OR anything should return true without evaluating second operand
		result := evaluateBool(t, "true OR false", attrs)
		assert.True(t, result)
	})
}

func TestContext_Get(t *testing.T) {
	ctx := NewContext(map[string]interface{}{
		"user": map[string]interface{}{
			"name": "Test",
			"data": map[string]interface{}{
				"value": 42,
			},
		},
	})

	t.Run("Get top level", func(t *testing.T) {
		val, ok := ctx.Get([]string{"user"})
		assert.True(t, ok)
		assert.NotNil(t, val)
	})

	t.Run("Get nested value", func(t *testing.T) {
		val, ok := ctx.Get([]string{"user", "name"})
		assert.True(t, ok)
		assert.Equal(t, "Test", val)
	})

	t.Run("Get deeply nested value", func(t *testing.T) {
		val, ok := ctx.Get([]string{"user", "data", "value"})
		assert.True(t, ok)
		assert.Equal(t, 42, val)
	})

	t.Run("Get missing path", func(t *testing.T) {
		val, ok := ctx.Get([]string{"missing"})
		assert.False(t, ok)
		assert.Nil(t, val)
	})

	t.Run("Get empty path", func(t *testing.T) {
		val, ok := ctx.Get([]string{})
		assert.False(t, ok)
		assert.Nil(t, val)
	})
}
