package ast

import "fmt"

// TokenType represents the type of token in the DSL
type TokenType int

const (
	// Special tokens
	ILLEGAL TokenType = iota
	EOF

	// Identifiers and literals
	IDENT  // user, country, email
	STRING // "US", "admin"
	NUMBER // 123, 45.67
	TRUE   // true
	FALSE  // false

	// Operators
	AND // AND, &&
	OR  // OR, ||
	NOT // NOT, !

	// Comparison operators
	EQ  // ==
	NEQ // !=
	GT  // >
	GTE // >=
	LT  // <
	LTE // <=

	// String operators
	IN         // IN
	CONTAINS   // CONTAINS
	STARTSWITH // STARTSWITH
	ENDSWITH   // ENDSWITH

	// Delimiters
	LPAREN   // (
	RPAREN   // )
	LBRACKET // [
	RBRACKET // ]
	COMMA    // ,
	DOT      // .
)

var tokenNames = map[TokenType]string{
	ILLEGAL:    "ILLEGAL",
	EOF:        "EOF",
	IDENT:      "IDENT",
	STRING:     "STRING",
	NUMBER:     "NUMBER",
	TRUE:       "TRUE",
	FALSE:      "FALSE",
	AND:        "AND",
	OR:         "OR",
	NOT:        "NOT",
	EQ:         "==",
	NEQ:        "!=",
	GT:         ">",
	GTE:        ">=",
	LT:         "<",
	LTE:        "<=",
	IN:         "IN",
	CONTAINS:   "CONTAINS",
	STARTSWITH: "STARTSWITH",
	ENDSWITH:   "ENDSWITH",
	LPAREN:     "(",
	RPAREN:     ")",
	LBRACKET:   "[",
	RBRACKET:   "]",
	COMMA:      ",",
	DOT:        ".",
}

func (t TokenType) String() string {
	if name, ok := tokenNames[t]; ok {
		return name
	}
	return fmt.Sprintf("TokenType(%d)", t)
}

// Token represents a lexical token
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

// Node is the base interface for all AST nodes
type Node interface {
	node()
	String() string
}

// Expression is the interface for all expression nodes
type Expression interface {
	Node
	expression()
}

// BinaryExpr represents a binary expression (left op right)
type BinaryExpr struct {
	Left     Expression
	Operator TokenType
	Right    Expression
}

func (b *BinaryExpr) node()       {}
func (b *BinaryExpr) expression() {}
func (b *BinaryExpr) String() string {
	return fmt.Sprintf("(%s %s %s)", b.Left.String(), b.Operator.String(), b.Right.String())
}

// UnaryExpr represents a unary expression (op operand)
type UnaryExpr struct {
	Operator TokenType
	Operand  Expression
}

func (u *UnaryExpr) node()       {}
func (u *UnaryExpr) expression() {}
func (u *UnaryExpr) String() string {
	return fmt.Sprintf("(%s %s)", u.Operator.String(), u.Operand.String())
}

// Identifier represents an identifier path (e.g., user.country)
type Identifier struct {
	Path []string
}

func (i *Identifier) node()       {}
func (i *Identifier) expression() {}
func (i *Identifier) String() string {
	result := ""
	for idx, p := range i.Path {
		if idx > 0 {
			result += "."
		}
		result += p
	}
	return result
}

// StringLiteral represents a string literal
type StringLiteral struct {
	Value string
}

func (s *StringLiteral) node()       {}
func (s *StringLiteral) expression() {}
func (s *StringLiteral) String() string {
	return fmt.Sprintf("%q", s.Value)
}

// NumberLiteral represents a numeric literal
type NumberLiteral struct {
	Value float64
}

func (n *NumberLiteral) node()       {}
func (n *NumberLiteral) expression() {}
func (n *NumberLiteral) String() string {
	return fmt.Sprintf("%v", n.Value)
}

// BooleanLiteral represents a boolean literal
type BooleanLiteral struct {
	Value bool
}

func (b *BooleanLiteral) node()       {}
func (b *BooleanLiteral) expression() {}
func (b *BooleanLiteral) String() string {
	return fmt.Sprintf("%t", b.Value)
}

// ArrayLiteral represents an array literal [a, b, c]
type ArrayLiteral struct {
	Elements []Expression
}

func (a *ArrayLiteral) node()       {}
func (a *ArrayLiteral) expression() {}
func (a *ArrayLiteral) String() string {
	result := "["
	for idx, el := range a.Elements {
		if idx > 0 {
			result += ", "
		}
		result += el.String()
	}
	result += "]"
	return result
}

// InExpr represents an IN expression (left IN list)
type InExpr struct {
	Left Expression
	List Expression // ArrayLiteral
}

func (i *InExpr) node()       {}
func (i *InExpr) expression() {}
func (i *InExpr) String() string {
	return fmt.Sprintf("(%s IN %s)", i.Left.String(), i.List.String())
}

// FunctionCall represents a function call (e.g., percent(user.id))
type FunctionCall struct {
	Name      string
	Arguments []Expression
}

func (f *FunctionCall) node()       {}
func (f *FunctionCall) expression() {}
func (f *FunctionCall) String() string {
	result := f.Name + "("
	for idx, arg := range f.Arguments {
		if idx > 0 {
			result += ", "
		}
		result += arg.String()
	}
	result += ")"
	return result
}
