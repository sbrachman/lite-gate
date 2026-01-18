package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/litegate/lite-gate/internal/engine/ast"
	"github.com/litegate/lite-gate/internal/engine/lexer"
)

// Parser parses DSL expressions into an AST
type Parser struct {
	lexer     *lexer.Lexer
	curToken  ast.Token
	peekToken ast.Token
	errors    []string
}

// New creates a new Parser
func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		lexer:  l,
		errors: []string{},
	}
	// Read two tokens to initialize curToken and peekToken
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

// Errors returns parsing errors
func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) addError(msg string) {
	p.errors = append(p.errors, fmt.Sprintf("line %d, column %d: %s", p.curToken.Line, p.curToken.Column, msg))
}

// Parse parses the input and returns the AST
func (p *Parser) Parse() (ast.Expression, error) {
	expr := p.parseExpression(LOWEST)

	p.nextToken() // Advance from last token of expression to EOF

	if p.curToken.Type != ast.EOF {
		p.addError(fmt.Sprintf("unexpected token: %s", p.curToken.Literal))
	}

	if len(p.errors) > 0 {
		return nil, fmt.Errorf("parse errors: %v", p.errors)
	}

	return expr, nil
}

// Precedence levels
const (
	LOWEST    = iota
	OR_PREC   // OR
	AND_PREC  // AND
	NOT_PREC  // NOT
	COMPARE   // ==, !=, <, >, <=, >=
	STRING_OP // IN, CONTAINS, STARTSWITH, ENDSWITH
	PRIMARY   // literals, identifiers, function calls
)

func (p *Parser) getPrecedence(tokenType ast.TokenType) int {
	switch tokenType {
	case ast.OR:
		return OR_PREC
	case ast.AND:
		return AND_PREC
	case ast.EQ, ast.NEQ, ast.GT, ast.GTE, ast.LT, ast.LTE:
		return COMPARE
	case ast.IN, ast.CONTAINS, ast.STARTSWITH, ast.ENDSWITH:
		return STRING_OP
	default:
		return LOWEST
	}
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	var left ast.Expression

	switch p.curToken.Type {
	case ast.NOT:
		left = p.parseUnaryExpression()
	case ast.LPAREN:
		left = p.parseGroupedExpression()
	case ast.IDENT:
		left = p.parseIdentifierOrFunction()
	case ast.STRING:
		left = p.parseStringLiteral()
	case ast.NUMBER:
		left = p.parseNumberLiteral()
	case ast.TRUE, ast.FALSE:
		left = p.parseBooleanLiteral()
	case ast.LBRACKET:
		left = p.parseArrayLiteral()
	default:
		p.addError(fmt.Sprintf("unexpected token: %s", p.curToken.Literal))
		return nil
	}

	for p.peekToken.Type != ast.EOF && precedence < p.getPrecedence(p.peekToken.Type) {
		switch p.peekToken.Type {
		case ast.AND, ast.OR, ast.EQ, ast.NEQ, ast.GT, ast.GTE, ast.LT, ast.LTE,
			ast.CONTAINS, ast.STARTSWITH, ast.ENDSWITH:
			p.nextToken()
			left = p.parseBinaryExpression(left)
		case ast.IN:
			p.nextToken()
			left = p.parseInExpression(left)
		default:
			return left
		}
	}

	return left
}

func (p *Parser) parseUnaryExpression() ast.Expression {
	expr := &ast.UnaryExpr{
		Operator: p.curToken.Type,
	}
	p.nextToken()
	expr.Operand = p.parseExpression(NOT_PREC)
	return expr
}

func (p *Parser) parseBinaryExpression(left ast.Expression) ast.Expression {
	expr := &ast.BinaryExpr{
		Left:     left,
		Operator: p.curToken.Type,
	}

	precedence := p.getPrecedence(p.curToken.Type)
	p.nextToken()
	expr.Right = p.parseExpression(precedence)

	return expr
}

func (p *Parser) parseInExpression(left ast.Expression) ast.Expression {
	expr := &ast.InExpr{
		Left: left,
	}
	p.nextToken()

	if p.curToken.Type != ast.LBRACKET {
		p.addError(fmt.Sprintf("expected '[' after IN, got %s", p.curToken.Literal))
		return nil
	}

	expr.List = p.parseArrayLiteral()
	return expr
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken() // skip (

	expr := p.parseExpression(LOWEST)

	if p.peekToken.Type != ast.RPAREN {
		p.addError(fmt.Sprintf("expected ')', got %s", p.peekToken.Literal))
		return nil
	}
	p.nextToken() // move to )

	return expr
}

func (p *Parser) parseIdentifierOrFunction() ast.Expression {
	name := p.curToken.Literal

	// Check if this is a function call
	if p.peekToken.Type == ast.LPAREN {
		return p.parseFunctionCall(name)
	}

	// Otherwise, it's an identifier (possibly with dot notation)
	ident := &ast.Identifier{
		Path: []string{name},
	}

	for p.peekToken.Type == ast.DOT {
		p.nextToken() // move to .
		p.nextToken() // move to next part (might be IDENT or a keyword like ENDSWITH)

		// Allow keywords as identifiers in paths
		nextPart := p.curToken.Literal

		// If followed by '(', it's a method call on the identifier parsed so far
		if p.peekToken.Type == ast.LPAREN {
			return p.parseMethodCall(ident, nextPart)
		}

		if p.curToken.Type != ast.IDENT && !isKeyword(p.curToken.Type) {
			p.addError(fmt.Sprintf("expected identifier after '.', got %s", p.curToken.Literal))
			return nil
		}
		ident.Path = append(ident.Path, nextPart)
	}

	return ident
}

func (p *Parser) parseMethodCall(receiver ast.Expression, methodName string) ast.Expression {
	p.nextToken() // move to (
	p.nextToken() // skip (

	args := []ast.Expression{}
	if p.curToken.Type != ast.RPAREN {
		args = append(args, p.parseExpression(LOWEST))
		for p.peekToken.Type == ast.COMMA {
			p.nextToken() // move to ,
			p.nextToken() // skip ,
			args = append(args, p.parseExpression(LOWEST))
		}

		if p.peekToken.Type != ast.RPAREN {
			p.addError(fmt.Sprintf("expected ')', got %s", p.peekToken.Literal))
			return nil
		}
		p.nextToken() // move to )
	}

	if p.curToken.Type != ast.RPAREN {
		p.addError(fmt.Sprintf("expected ')', got %s", p.curToken.Literal))
		return nil
	}
	// p.curToken is RPAREN, leave it there. The calling function or main loop will handle advancing/precedence checks.

	// Transform string methods to BinaryExpr
	methodUpper := strings.ToUpper(methodName)
	switch methodUpper {
	case "CONTAINS":
		if len(args) != 1 {
			p.addError("contains() requires 1 argument")
			return nil
		}
		return &ast.BinaryExpr{Left: receiver, Operator: ast.CONTAINS, Right: args[0]}
	case "STARTSWITH":
		if len(args) != 1 {
			p.addError("startsWith() requires 1 argument")
			return nil
		}
		return &ast.BinaryExpr{Left: receiver, Operator: ast.STARTSWITH, Right: args[0]}
	case "ENDSWITH":
		if len(args) != 1 {
			p.addError("endsWith() requires 1 argument")
			return nil
		}
		return &ast.BinaryExpr{Left: receiver, Operator: ast.ENDSWITH, Right: args[0]}
	}

	// Transform other methods to function calls (e.g., lower() -> lower(receiver))
	switch methodName {
	case "lower", "upper", "len":
		return &ast.FunctionCall{
			Name:      methodName,
			Arguments: append([]ast.Expression{receiver}, args...),
		}
	}

	p.addError(fmt.Sprintf("unknown method: %s", methodName))
	return nil
}

func isKeyword(t ast.TokenType) bool {
	switch t {
	case ast.AND, ast.OR, ast.NOT, ast.IN, ast.CONTAINS, ast.STARTSWITH, ast.ENDSWITH, ast.TRUE, ast.FALSE:
		return true
	default:
		return false
	}
}

func (p *Parser) parseFunctionCall(name string) ast.Expression {
	fn := &ast.FunctionCall{
		Name:      name,
		Arguments: []ast.Expression{},
	}

	p.nextToken() // move to (
	p.nextToken() // skip (

	if p.curToken.Type == ast.RPAREN {
		// p.nextToken() // Do not consume RPAREN here, let the caller or flow handle it?
		// actually looking at other successful parses, parseExpression doesn't consume trailing token?
		// But parseGroupedExpression does: p.nextToken() // move to )
		// So here we should probably leave curToken at RPAREN?
		// Let's look at how parseFunctionCall was structured:
		// if p.curToken.Type == ast.RPAREN { p.nextToken(); return fn }
		// It consumes it.
		return fn
	}

	fn.Arguments = append(fn.Arguments, p.parseExpression(LOWEST))

	for p.peekToken.Type == ast.COMMA {
		p.nextToken() // move to ,
		p.nextToken() // skip ,
		fn.Arguments = append(fn.Arguments, p.parseExpression(LOWEST))
	}

	if p.peekToken.Type != ast.RPAREN {
		p.addError(fmt.Sprintf("expected ')' in function call, got %s", p.peekToken.Literal))
		return nil
	}
	p.nextToken() // consume )

	return fn
}

func (p *Parser) parseStringLiteral() ast.Expression {
	lit := &ast.StringLiteral{Value: p.curToken.Literal}
	return lit
}

func (p *Parser) parseNumberLiteral() ast.Expression {
	val, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		p.addError(fmt.Sprintf("invalid number: %s", p.curToken.Literal))
		return nil
	}
	lit := &ast.NumberLiteral{Value: val}
	return lit
}

func (p *Parser) parseBooleanLiteral() ast.Expression {
	lit := &ast.BooleanLiteral{Value: p.curToken.Type == ast.TRUE}
	return lit
}

func (p *Parser) parseArrayLiteral() ast.Expression {
	arr := &ast.ArrayLiteral{Elements: []ast.Expression{}}

	p.nextToken() // skip [

	if p.curToken.Type == ast.RBRACKET {
		return arr
	}

	arr.Elements = append(arr.Elements, p.parseExpression(LOWEST))

	for p.peekToken.Type == ast.COMMA {
		p.nextToken() // move to ,
		p.nextToken() // skip ,
		arr.Elements = append(arr.Elements, p.parseExpression(LOWEST))
	}

	if p.peekToken.Type != ast.RBRACKET {
		p.addError(fmt.Sprintf("expected ']', got %s", p.peekToken.Literal))
		return nil
	}
	p.nextToken() // consume ]

	return arr
}
