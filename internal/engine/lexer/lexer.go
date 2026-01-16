package lexer

import (
	"strings"
	"unicode"

	"github.com/litegate/lite-gate/internal/engine/ast"
)

// Lexer tokenizes the input DSL expression
type Lexer struct {
	input   string
	pos     int  // current position in input
	readPos int  // current reading position (after current char)
	ch      byte // current char under examination
	line    int
	column  int
}

// New creates a new Lexer
func New(input string) *Lexer {
	l := &Lexer{
		input:  input,
		line:   1,
		column: 0,
	}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPos >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPos]
	}
	l.pos = l.readPos
	l.readPos++
	l.column++

	if l.ch == '\n' {
		l.line++
		l.column = 0
	}
}

func (l *Lexer) peekChar() byte {
	if l.readPos >= len(l.input) {
		return 0
	}
	return l.input[l.readPos]
}

// NextToken returns the next token from the input
func (l *Lexer) NextToken() ast.Token {
	l.skipWhitespace()

	tok := ast.Token{
		Line:   l.line,
		Column: l.column,
	}

	switch l.ch {
	case '(':
		tok.Type = ast.LPAREN
		tok.Literal = "("
	case ')':
		tok.Type = ast.RPAREN
		tok.Literal = ")"
	case '[':
		tok.Type = ast.LBRACKET
		tok.Literal = "["
	case ']':
		tok.Type = ast.RBRACKET
		tok.Literal = "]"
	case ',':
		tok.Type = ast.COMMA
		tok.Literal = ","
	case '.':
		tok.Type = ast.DOT
		tok.Literal = "."
	case '=':
		if l.peekChar() == '=' {
			l.readChar()
			tok.Type = ast.EQ
			tok.Literal = "=="
		} else {
			tok.Type = ast.ILLEGAL
			tok.Literal = string(l.ch)
		}
	case '!':
		if l.peekChar() == '=' {
			l.readChar()
			tok.Type = ast.NEQ
			tok.Literal = "!="
		} else {
			tok.Type = ast.NOT
			tok.Literal = "!"
		}
	case '>':
		if l.peekChar() == '=' {
			l.readChar()
			tok.Type = ast.GTE
			tok.Literal = ">="
		} else {
			tok.Type = ast.GT
			tok.Literal = ">"
		}
	case '<':
		if l.peekChar() == '=' {
			l.readChar()
			tok.Type = ast.LTE
			tok.Literal = "<="
		} else {
			tok.Type = ast.LT
			tok.Literal = "<"
		}
	case '&':
		if l.peekChar() == '&' {
			l.readChar()
			tok.Type = ast.AND
			tok.Literal = "&&"
		} else {
			tok.Type = ast.ILLEGAL
			tok.Literal = string(l.ch)
		}
	case '|':
		if l.peekChar() == '|' {
			l.readChar()
			tok.Type = ast.OR
			tok.Literal = "||"
		} else {
			tok.Type = ast.ILLEGAL
			tok.Literal = string(l.ch)
		}
	case '"', '\'':
		tok.Type = ast.STRING
		tok.Literal = l.readString(l.ch)
	case 0:
		tok.Type = ast.EOF
		tok.Literal = ""
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = lookupKeyword(tok.Literal)
			return tok
		} else if isDigit(l.ch) || (l.ch == '-' && isDigit(l.peekChar())) {
			tok.Type = ast.NUMBER
			tok.Literal = l.readNumber()
			return tok
		} else {
			tok.Type = ast.ILLEGAL
			tok.Literal = string(l.ch)
		}
	}

	l.readChar()
	return tok
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func (l *Lexer) readIdentifier() string {
	start := l.pos
	for isLetter(l.ch) || isDigit(l.ch) || l.ch == '_' {
		l.readChar()
	}
	return l.input[start:l.pos]
}

func (l *Lexer) readNumber() string {
	start := l.pos

	// Handle negative numbers
	if l.ch == '-' {
		l.readChar()
	}

	for isDigit(l.ch) {
		l.readChar()
	}

	// Handle decimal numbers
	if l.ch == '.' && isDigit(l.peekChar()) {
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}
	}

	return l.input[start:l.pos]
}

func (l *Lexer) readString(quote byte) string {
	l.readChar() // skip opening quote
	start := l.pos

	for l.ch != quote && l.ch != 0 {
		if l.ch == '\\' && l.peekChar() == quote {
			l.readChar()
		}
		l.readChar()
	}

	str := l.input[start:l.pos]
	return str
}

func isLetter(ch byte) bool {
	return unicode.IsLetter(rune(ch)) || ch == '_'
}

func isDigit(ch byte) bool {
	return unicode.IsDigit(rune(ch))
}

var keywords = map[string]ast.TokenType{
	"AND":        ast.AND,
	"and":        ast.AND,
	"OR":         ast.OR,
	"or":         ast.OR,
	"NOT":        ast.NOT,
	"not":        ast.NOT,
	"IN":         ast.IN,
	"in":         ast.IN,
	"CONTAINS":   ast.CONTAINS,
	"contains":   ast.CONTAINS,
	"STARTSWITH": ast.STARTSWITH,
	"startswith": ast.STARTSWITH,
	"ENDSWITH":   ast.ENDSWITH,
	"endswith":   ast.ENDSWITH,
	"true":       ast.TRUE,
	"TRUE":       ast.TRUE,
	"false":      ast.FALSE,
	"FALSE":      ast.FALSE,
}

func lookupKeyword(ident string) ast.TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	// Also check case-insensitive for common keywords
	upper := strings.ToUpper(ident)
	if tok, ok := keywords[upper]; ok {
		return tok
	}
	return ast.IDENT
}
