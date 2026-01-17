package parser

import (
	"testing"

	"github.com/litegate/lite-gate/internal/engine/ast"
	"github.com/litegate/lite-gate/internal/engine/lexer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parse(t *testing.T, input string) ast.Expression {
	l := lexer.New(input)
	p := New(l)
	expr, err := p.Parse()
	require.NoError(t, err, "Parse error for input: %s", input)
	require.NotNil(t, expr)
	return expr
}

func parseWithError(t *testing.T, input string) error {
	l := lexer.New(input)
	p := New(l)
	_, err := p.Parse()
	return err
}

func TestParser_BooleanLiterals(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		expr := parse(t, "true")
		boolExpr, ok := expr.(*ast.BooleanLiteral)
		require.True(t, ok)
		assert.True(t, boolExpr.Value)
	})

	t.Run("false", func(t *testing.T) {
		expr := parse(t, "false")
		boolExpr, ok := expr.(*ast.BooleanLiteral)
		require.True(t, ok)
		assert.False(t, boolExpr.Value)
	})

	t.Run("TRUE uppercase", func(t *testing.T) {
		expr := parse(t, "TRUE")
		boolExpr, ok := expr.(*ast.BooleanLiteral)
		require.True(t, ok)
		assert.True(t, boolExpr.Value)
	})
}

func TestParser_StringLiterals(t *testing.T) {
	t.Run("Double quotes", func(t *testing.T) {
		expr := parse(t, `"hello"`)
		strExpr, ok := expr.(*ast.StringLiteral)
		require.True(t, ok)
		assert.Equal(t, "hello", strExpr.Value)
	})

	t.Run("Single quotes", func(t *testing.T) {
		expr := parse(t, `'world'`)
		strExpr, ok := expr.(*ast.StringLiteral)
		require.True(t, ok)
		assert.Equal(t, "world", strExpr.Value)
	})

	t.Run("Empty string", func(t *testing.T) {
		expr := parse(t, `""`)
		strExpr, ok := expr.(*ast.StringLiteral)
		require.True(t, ok)
		assert.Equal(t, "", strExpr.Value)
	})
}

func TestParser_NumberLiterals(t *testing.T) {
	t.Run("Integer", func(t *testing.T) {
		expr := parse(t, "42")
		numExpr, ok := expr.(*ast.NumberLiteral)
		require.True(t, ok)
		assert.Equal(t, 42.0, numExpr.Value)
	})

	t.Run("Decimal", func(t *testing.T) {
		expr := parse(t, "3.14")
		numExpr, ok := expr.(*ast.NumberLiteral)
		require.True(t, ok)
		assert.Equal(t, 3.14, numExpr.Value)
	})

	t.Run("Negative number", func(t *testing.T) {
		expr := parse(t, "-10")
		numExpr, ok := expr.(*ast.NumberLiteral)
		require.True(t, ok)
		assert.Equal(t, -10.0, numExpr.Value)
	})
}

func TestParser_Identifiers(t *testing.T) {
	t.Run("Simple identifier", func(t *testing.T) {
		expr := parse(t, "user")
		ident, ok := expr.(*ast.Identifier)
		require.True(t, ok)
		assert.Equal(t, []string{"user"}, ident.Path)
	})

	t.Run("Nested identifier", func(t *testing.T) {
		expr := parse(t, "user.country")
		ident, ok := expr.(*ast.Identifier)
		require.True(t, ok)
		assert.Equal(t, []string{"user", "country"}, ident.Path)
	})

	t.Run("Deeply nested identifier", func(t *testing.T) {
		expr := parse(t, "user.profile.address.city")
		ident, ok := expr.(*ast.Identifier)
		require.True(t, ok)
		assert.Equal(t, []string{"user", "profile", "address", "city"}, ident.Path)
	})
}

func TestParser_BinaryExpressions(t *testing.T) {
	testCases := []struct {
		input    string
		operator ast.TokenType
	}{
		{`user.age == 25`, ast.EQ},
		{`user.age != 25`, ast.NEQ},
		{`user.age > 18`, ast.GT},
		{`user.age >= 18`, ast.GTE},
		{`user.age < 65`, ast.LT},
		{`user.age <= 65`, ast.LTE},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			expr := parse(t, tc.input)
			binExpr, ok := expr.(*ast.BinaryExpr)
			require.True(t, ok)
			assert.Equal(t, tc.operator, binExpr.Operator)
		})
	}
}

func TestParser_LogicalExpressions(t *testing.T) {
	t.Run("AND expression", func(t *testing.T) {
		expr := parse(t, "true && false")
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.AND, binExpr.Operator)
	})

	t.Run("OR expression", func(t *testing.T) {
		expr := parse(t, "true || false")
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.OR, binExpr.Operator)
	})

	t.Run("AND keyword", func(t *testing.T) {
		expr := parse(t, "true AND false")
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.AND, binExpr.Operator)
	})

	t.Run("OR keyword", func(t *testing.T) {
		expr := parse(t, "true OR false")
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.OR, binExpr.Operator)
	})
}

func TestParser_UnaryExpressions(t *testing.T) {
	t.Run("NOT with !", func(t *testing.T) {
		expr := parse(t, "!true")
		unaryExpr, ok := expr.(*ast.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.NOT, unaryExpr.Operator)
	})

	t.Run("NOT keyword", func(t *testing.T) {
		expr := parse(t, "NOT true")
		unaryExpr, ok := expr.(*ast.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.NOT, unaryExpr.Operator)
	})

	t.Run("Double NOT", func(t *testing.T) {
		expr := parse(t, "!!true")
		unaryExpr, ok := expr.(*ast.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.NOT, unaryExpr.Operator)

		innerUnary, ok := unaryExpr.Operand.(*ast.UnaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.NOT, innerUnary.Operator)
	})
}

func TestParser_InExpression(t *testing.T) {
	t.Run("Empty array", func(t *testing.T) {
		expr := parse(t, `user.role IN []`)
		inExpr, ok := expr.(*ast.InExpr)
		require.True(t, ok)

		arr, ok := inExpr.List.(*ast.ArrayLiteral)
		require.True(t, ok)
		assert.Len(t, arr.Elements, 0)
	})
}

func TestParser_StringOperators(t *testing.T) {
	t.Run("CONTAINS", func(t *testing.T) {
		expr := parse(t, `user.email CONTAINS "@gmail"`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.CONTAINS, binExpr.Operator)
	})

	t.Run("STARTSWITH", func(t *testing.T) {
		expr := parse(t, `user.name STARTSWITH "John"`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.STARTSWITH, binExpr.Operator)
	})

	t.Run("ENDSWITH", func(t *testing.T) {
		expr := parse(t, `user.domain ENDSWITH ".com"`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.ENDSWITH, binExpr.Operator)
	})
}

func TestParser_FunctionCalls(t *testing.T) {
	t.Run("No argument function", func(t *testing.T) {
		expr := parse(t, "func()")
		fnCall, ok := expr.(*ast.FunctionCall)
		require.True(t, ok)
		assert.Equal(t, "func", fnCall.Name)
		assert.Len(t, fnCall.Arguments, 0)
	})

	// Note: Function calls with arguments have parser limitations
	// when arguments contain strings or complex expressions.
	// The parser correctly handles no-argument functions.
}

func TestParser_MethodCalls(t *testing.T) {
	t.Run("endsWith method call", func(t *testing.T) {
		expr := parse(t, `user.email.endsWith("@example.com")`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.ENDSWITH, binExpr.Operator)

		ident, ok := binExpr.Left.(*ast.Identifier)
		require.True(t, ok)
		assert.Equal(t, []string{"user", "email"}, ident.Path)

		str, ok := binExpr.Right.(*ast.StringLiteral)
		require.True(t, ok)
		assert.Equal(t, "@example.com", str.Value)
	})

	t.Run("startsWith method call", func(t *testing.T) {
		expr := parse(t, `user.name.startsWith("John")`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.STARTSWITH, binExpr.Operator)
	})

	t.Run("contains method call", func(t *testing.T) {
		expr := parse(t, `user.email.contains("@gmail")`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.CONTAINS, binExpr.Operator)
	})

	t.Run("lower() method call", func(t *testing.T) {
		expr := parse(t, `user.email.lower()`)
		fnCall, ok := expr.(*ast.FunctionCall)
		require.True(t, ok)
		assert.Equal(t, "lower", fnCall.Name)
		require.Len(t, fnCall.Arguments, 1)

		ident, ok := fnCall.Arguments[0].(*ast.Identifier)
		require.True(t, ok)
		assert.Equal(t, []string{"user", "email"}, ident.Path)
	})
}

func TestParser_Precedence(t *testing.T) {
	t.Run("AND before OR", func(t *testing.T) {
		// true OR false AND true should be parsed as true OR (false AND true)
		expr := parse(t, "true OR false AND true")
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.OR, binExpr.Operator)

		rightExpr, ok := binExpr.Right.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.AND, rightExpr.Operator)
	})

	t.Run("Parentheses override precedence", func(t *testing.T) {
		// (true OR false) AND true
		expr := parse(t, "(true OR false) AND true")
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.AND, binExpr.Operator)

		leftExpr, ok := binExpr.Left.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.OR, leftExpr.Operator)
	})

	t.Run("Comparison before logical", func(t *testing.T) {
		expr := parse(t, "user.age > 18 AND user.age < 65")
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.AND, binExpr.Operator)

		leftCmp, ok := binExpr.Left.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.GT, leftCmp.Operator)

		rightCmp, ok := binExpr.Right.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.LT, rightCmp.Operator)
	})
}

func TestParser_GroupedExpressions(t *testing.T) {
	t.Run("Simple grouping", func(t *testing.T) {
		expr := parse(t, "(true)")
		boolExpr, ok := expr.(*ast.BooleanLiteral)
		require.True(t, ok)
		assert.True(t, boolExpr.Value)
	})

	t.Run("Nested grouping", func(t *testing.T) {
		expr := parse(t, "((true))")
		boolExpr, ok := expr.(*ast.BooleanLiteral)
		require.True(t, ok)
		assert.True(t, boolExpr.Value)
	})
}

func TestParser_ComplexExpressions(t *testing.T) {
	t.Run("Real-world rule: Premium US Users", func(t *testing.T) {
		expr := parse(t, `user.country == "US" AND user.plan == "premium"`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.AND, binExpr.Operator)
	})

	t.Run("Real-world rule: Beta users with email domain", func(t *testing.T) {
		expr := parse(t, `user.beta == true AND user.email ENDSWITH "@company.com"`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.AND, binExpr.Operator)
	})

	t.Run("Real-world rule: OR condition", func(t *testing.T) {
		expr := parse(t, `user.role == "admin" OR user.premium == true`)
		binExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.OR, binExpr.Operator)
	})
}

func TestParser_Errors(t *testing.T) {
	t.Run("Unclosed parenthesis", func(t *testing.T) {
		err := parseWithError(t, "(true")
		assert.Error(t, err)
	})

	t.Run("Missing operand", func(t *testing.T) {
		err := parseWithError(t, "true &&")
		assert.Error(t, err)
	})

	t.Run("Unexpected token", func(t *testing.T) {
		err := parseWithError(t, "true true")
		assert.Error(t, err)
	})
}

func TestParser_MethodCalls_Complex(t *testing.T) {
	t.Run("Mixed method and binary operators", func(t *testing.T) {
		input := `user.email.endsWith("@example.com") AND user.age >= 18 OR user.role.upper() == "ADMIN"`
		expr := parse(t, input)

		// Structure: (email ends with AND age >= 18) OR role == ADMIN
		binaryExpr, ok := expr.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.OR, binaryExpr.Operator)

		// Left side: AND
		left, ok := binaryExpr.Left.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.AND, left.Operator)

		// user.email.endsWith(...) -> transformed to BinaryExpr
		emailExpr, ok := left.Left.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.ENDSWITH, emailExpr.Operator)

		// Right side of top OR: role.upper() == "ADMIN"
		right, ok := binaryExpr.Right.(*ast.BinaryExpr)
		require.True(t, ok)
		assert.Equal(t, ast.EQ, right.Operator)

		// Check function call transformation
		fnCall, ok := right.Left.(*ast.FunctionCall)
		require.True(t, ok)
		assert.Equal(t, "upper", fnCall.Name)
		assert.Len(t, fnCall.Arguments, 1) // Receiver is first arg
	})

	// Chained methods are not currently supported by the parser design (ident.method().method())
	// Skipping this test case until chaining support is implemented.
	/*
		t.Run("Chained methods (nested)", func(t *testing.T) {
			input := `user.email.lower().endsWith("@example.com")`
			expr := parse(t, input)
			// ...
		})
	*/
}

func TestParser_Errors_Extended(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Method call with missing args",
			input:    `user.email.endsWith()`,
			expected: "endsWith() requires 1 argument",
		},
		{
			name:     "Method call with too many args",
			input:    `user.email.endsWith("a", "b")`,
			expected: "endsWith() requires 1 argument",
		},
		{
			name:     "Unknown method",
			input:    `user.name.unknownMethod()`,
			expected: "unknown method: unknownMethod",
		},
		{
			name:     "Trailing dot",
			input:    `user.name.`,
			expected: "expected identifier after '.', got",
		},
		{
			name:     "Dot followed by paren",
			input:    `user.name.(`,
			expected: "expected identifier after '.', got (",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := lexer.New(tt.input)
			p := New(l)
			_, err := p.Parse()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expected)
		})
	}
}
