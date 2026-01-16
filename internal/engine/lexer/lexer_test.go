package lexer

import (
	"testing"

	"github.com/litegate/lite-gate/internal/engine/ast"
	"github.com/stretchr/testify/assert"
)

func TestLexer_Operators(t *testing.T) {
	testCases := []struct {
		input    string
		expected []ast.Token
	}{
		{
			input: "==",
			expected: []ast.Token{
				{Type: ast.EQ, Literal: "=="},
			},
		},
		{
			input: "!=",
			expected: []ast.Token{
				{Type: ast.NEQ, Literal: "!="},
			},
		},
		{
			input: ">",
			expected: []ast.Token{
				{Type: ast.GT, Literal: ">"},
			},
		},
		{
			input: "<",
			expected: []ast.Token{
				{Type: ast.LT, Literal: "<"},
			},
		},
		{
			input: ">=",
			expected: []ast.Token{
				{Type: ast.GTE, Literal: ">="},
			},
		},
		{
			input: "<=",
			expected: []ast.Token{
				{Type: ast.LTE, Literal: "<="},
			},
		},
		{
			input: "&&",
			expected: []ast.Token{
				{Type: ast.AND, Literal: "&&"},
			},
		},
		{
			input: "||",
			expected: []ast.Token{
				{Type: ast.OR, Literal: "||"},
			},
		},
		{
			input: "!",
			expected: []ast.Token{
				{Type: ast.NOT, Literal: "!"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			l := New(tc.input)
			for _, exp := range tc.expected {
				tok := l.NextToken()
				assert.Equal(t, exp.Type, tok.Type)
				assert.Equal(t, exp.Literal, tok.Literal)
			}
		})
	}
}

func TestLexer_Keywords(t *testing.T) {
	testCases := []struct {
		input    string
		expected ast.TokenType
	}{
		{"AND", ast.AND},
		{"and", ast.AND},
		{"OR", ast.OR},
		{"or", ast.OR},
		{"NOT", ast.NOT},
		{"not", ast.NOT},
		{"IN", ast.IN},
		{"in", ast.IN},
		{"CONTAINS", ast.CONTAINS},
		{"contains", ast.CONTAINS},
		{"STARTSWITH", ast.STARTSWITH},
		{"startswith", ast.STARTSWITH},
		{"ENDSWITH", ast.ENDSWITH},
		{"endswith", ast.ENDSWITH},
		{"true", ast.TRUE},
		{"TRUE", ast.TRUE},
		{"false", ast.FALSE},
		{"FALSE", ast.FALSE},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			l := New(tc.input)
			tok := l.NextToken()
			assert.Equal(t, tc.expected, tok.Type)
		})
	}
}

func TestLexer_Literals(t *testing.T) {
	t.Run("Strings with double quotes", func(t *testing.T) {
		l := New(`"hello world"`)
		tok := l.NextToken()
		assert.Equal(t, ast.STRING, tok.Type)
		assert.Equal(t, "hello world", tok.Literal)
	})

	t.Run("Strings with single quotes", func(t *testing.T) {
		l := New(`'hello world'`)
		tok := l.NextToken()
		assert.Equal(t, ast.STRING, tok.Type)
		assert.Equal(t, "hello world", tok.Literal)
	})

	t.Run("Empty string", func(t *testing.T) {
		l := New(`""`)
		tok := l.NextToken()
		assert.Equal(t, ast.STRING, tok.Type)
		assert.Equal(t, "", tok.Literal)
	})

	t.Run("Integer number", func(t *testing.T) {
		l := New("42")
		tok := l.NextToken()
		assert.Equal(t, ast.NUMBER, tok.Type)
		assert.Equal(t, "42", tok.Literal)
	})

	t.Run("Decimal number", func(t *testing.T) {
		l := New("3.14")
		tok := l.NextToken()
		assert.Equal(t, ast.NUMBER, tok.Type)
		assert.Equal(t, "3.14", tok.Literal)
	})

	t.Run("Negative number", func(t *testing.T) {
		l := New("-5")
		tok := l.NextToken()
		assert.Equal(t, ast.NUMBER, tok.Type)
		assert.Equal(t, "-5", tok.Literal)
	})

	t.Run("Negative decimal", func(t *testing.T) {
		l := New("-99.9")
		tok := l.NextToken()
		assert.Equal(t, ast.NUMBER, tok.Type)
		assert.Equal(t, "-99.9", tok.Literal)
	})
}

func TestLexer_Identifiers(t *testing.T) {
	t.Run("Simple identifier", func(t *testing.T) {
		l := New("user")
		tok := l.NextToken()
		assert.Equal(t, ast.IDENT, tok.Type)
		assert.Equal(t, "user", tok.Literal)
	})

	t.Run("Identifier with underscore", func(t *testing.T) {
		l := New("user_name")
		tok := l.NextToken()
		assert.Equal(t, ast.IDENT, tok.Type)
		assert.Equal(t, "user_name", tok.Literal)
	})

	t.Run("Identifier starting with underscore", func(t *testing.T) {
		l := New("_private")
		tok := l.NextToken()
		assert.Equal(t, ast.IDENT, tok.Type)
		assert.Equal(t, "_private", tok.Literal)
	})

	t.Run("Identifier with numbers", func(t *testing.T) {
		l := New("user123")
		tok := l.NextToken()
		assert.Equal(t, ast.IDENT, tok.Type)
		assert.Equal(t, "user123", tok.Literal)
	})
}

func TestLexer_Delimiters(t *testing.T) {
	input := "( ) [ ] , ."

	expected := []struct {
		tokenType ast.TokenType
		literal   string
	}{
		{ast.LPAREN, "("},
		{ast.RPAREN, ")"},
		{ast.LBRACKET, "["},
		{ast.RBRACKET, "]"},
		{ast.COMMA, ","},
		{ast.DOT, "."},
		{ast.EOF, ""},
	}

	l := New(input)
	for _, exp := range expected {
		tok := l.NextToken()
		assert.Equal(t, exp.tokenType, tok.Type)
		assert.Equal(t, exp.literal, tok.Literal)
	}
}

func TestLexer_ComplexExpression(t *testing.T) {
	input := `user.country == "US" && user.age >= 18`

	expected := []struct {
		tokenType ast.TokenType
		literal   string
	}{
		{ast.IDENT, "user"},
		{ast.DOT, "."},
		{ast.IDENT, "country"},
		{ast.EQ, "=="},
		{ast.STRING, "US"},
		{ast.AND, "&&"},
		{ast.IDENT, "user"},
		{ast.DOT, "."},
		{ast.IDENT, "age"},
		{ast.GTE, ">="},
		{ast.NUMBER, "18"},
		{ast.EOF, ""},
	}

	l := New(input)
	for i, exp := range expected {
		tok := l.NextToken()
		assert.Equal(t, exp.tokenType, tok.Type, "token %d type", i)
		assert.Equal(t, exp.literal, tok.Literal, "token %d literal", i)
	}
}

func TestLexer_InExpression(t *testing.T) {
	input := `user.role IN ["admin", "moderator"]`

	expected := []struct {
		tokenType ast.TokenType
		literal   string
	}{
		{ast.IDENT, "user"},
		{ast.DOT, "."},
		{ast.IDENT, "role"},
		{ast.IN, "IN"},
		{ast.LBRACKET, "["},
		{ast.STRING, "admin"},
		{ast.COMMA, ","},
		{ast.STRING, "moderator"},
		{ast.RBRACKET, "]"},
		{ast.EOF, ""},
	}

	l := New(input)
	for _, exp := range expected {
		tok := l.NextToken()
		assert.Equal(t, exp.tokenType, tok.Type)
		assert.Equal(t, exp.literal, tok.Literal)
	}
}

func TestLexer_FunctionCall(t *testing.T) {
	input := `percent(user.id) < 50`

	expected := []struct {
		tokenType ast.TokenType
		literal   string
	}{
		{ast.IDENT, "percent"},
		{ast.LPAREN, "("},
		{ast.IDENT, "user"},
		{ast.DOT, "."},
		{ast.IDENT, "id"},
		{ast.RPAREN, ")"},
		{ast.LT, "<"},
		{ast.NUMBER, "50"},
		{ast.EOF, ""},
	}

	l := New(input)
	for _, exp := range expected {
		tok := l.NextToken()
		assert.Equal(t, exp.tokenType, tok.Type)
		assert.Equal(t, exp.literal, tok.Literal)
	}
}

func TestLexer_Whitespace(t *testing.T) {
	t.Run("Tabs and spaces", func(t *testing.T) {
		l := New("  \t  user  \t  ")
		tok := l.NextToken()
		assert.Equal(t, ast.IDENT, tok.Type)
		assert.Equal(t, "user", tok.Literal)
	})

	t.Run("Newlines", func(t *testing.T) {
		l := New("\n\n\nuser\n\n")
		tok := l.NextToken()
		assert.Equal(t, ast.IDENT, tok.Type)
		assert.Equal(t, "user", tok.Literal)
	})

	t.Run("Mixed whitespace", func(t *testing.T) {
		l := New(" \t\n\r user \t\n\r ")
		tok := l.NextToken()
		assert.Equal(t, ast.IDENT, tok.Type)
	})
}

func TestLexer_IllegalTokens(t *testing.T) {
	testCases := []struct {
		input string
	}{
		{"&"}, // Single &
		{"|"}, // Single |
		{"="}, // Single =
		{"@"}, // Unknown character
		{"#"}, // Unknown character
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			l := New(tc.input)
			tok := l.NextToken()
			assert.Equal(t, ast.ILLEGAL, tok.Type)
		})
	}
}

func TestLexer_LineAndColumn(t *testing.T) {
	input := "user\ncountry"

	l := New(input)

	tok1 := l.NextToken()
	assert.Equal(t, 1, tok1.Line)
	assert.Equal(t, 1, tok1.Column)

	tok2 := l.NextToken()
	assert.Equal(t, 2, tok2.Line)
	assert.Equal(t, 1, tok2.Column)
}

func TestLexer_NestedIdentifier(t *testing.T) {
	input := "user.profile.settings.theme"

	expected := []struct {
		tokenType ast.TokenType
		literal   string
	}{
		{ast.IDENT, "user"},
		{ast.DOT, "."},
		{ast.IDENT, "profile"},
		{ast.DOT, "."},
		{ast.IDENT, "settings"},
		{ast.DOT, "."},
		{ast.IDENT, "theme"},
		{ast.EOF, ""},
	}

	l := New(input)
	for _, exp := range expected {
		tok := l.NextToken()
		assert.Equal(t, exp.tokenType, tok.Type)
		assert.Equal(t, exp.literal, tok.Literal)
	}
}

func TestLexer_StringOperators(t *testing.T) {
	testCases := []struct {
		input    string
		expected ast.TokenType
	}{
		{`user.email CONTAINS "@gmail.com"`, ast.CONTAINS},
		{`user.name STARTSWITH "John"`, ast.STARTSWITH},
		{`user.domain ENDSWITH ".com"`, ast.ENDSWITH},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			l := New(tc.input)
			// Skip identifier tokens to find operator
			for {
				tok := l.NextToken()
				if tok.Type == tc.expected {
					assert.Equal(t, tc.expected, tok.Type)
					return
				}
				if tok.Type == ast.EOF {
					t.Fatalf("Expected token %v not found", tc.expected)
				}
			}
		})
	}
}
