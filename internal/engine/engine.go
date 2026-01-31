package engine

import (
	"errors"
	"fmt"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/litegate/lite-gate/internal/engine/ast"
	"github.com/litegate/lite-gate/internal/engine/evaluator"
	"github.com/litegate/lite-gate/internal/engine/lexer"
	"github.com/litegate/lite-gate/internal/engine/parser"
)

const defaultCacheSize = 10000

// Expression complexity limits to prevent DoS attacks
const (
	MaxExpressionLength = 4096  // Maximum length of expression string
	MaxExpressionDepth  = 50    // Maximum nesting depth
	MaxArrayElements    = 1000  // Maximum elements in array literals
)

var (
	ErrExpressionTooLong  = errors.New("expression exceeds maximum length")
	ErrExpressionTooDeep  = errors.New("expression exceeds maximum nesting depth")
	ErrArrayTooLarge      = errors.New("array literal exceeds maximum size")
)

// Engine is the main interface for parsing and evaluating rule expressions
type Engine struct {
	evaluator *evaluator.Evaluator
	cache     *lru.Cache[string, ast.Expression]
}

// New creates a new Engine with default cache size
func New() *Engine {
	return NewWithCacheSize(defaultCacheSize)
}

// NewWithCacheSize creates a new Engine with specified cache size
func NewWithCacheSize(cacheSize int) *Engine {
	cache, _ := lru.New[string, ast.Expression](cacheSize)
	return &Engine{
		evaluator: evaluator.New(),
		cache:     cache,
	}
}

// Parse parses a rule expression and returns the AST
func (e *Engine) Parse(expression string) (ast.Expression, error) {
	// Check expression length limit
	if len(expression) > MaxExpressionLength {
		return nil, ErrExpressionTooLong
	}

	// Check cache first
	if cached, ok := e.cache.Get(expression); ok {
		return cached, nil
	}

	// Parse the expression
	l := lexer.New(expression)
	p := parser.New(l)
	expr, err := p.Parse()
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	// Validate expression complexity
	if err := validateExpressionComplexity(expr, 0); err != nil {
		return nil, err
	}

	// Cache the result (LRU handles eviction automatically)
	e.cache.Add(expression, expr)

	return expr, nil
}

// validateExpressionComplexity checks the parsed AST for excessive depth or size
func validateExpressionComplexity(expr ast.Expression, depth int) error {
	if depth > MaxExpressionDepth {
		return ErrExpressionTooDeep
	}

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		if err := validateExpressionComplexity(e.Left, depth+1); err != nil {
			return err
		}
		if err := validateExpressionComplexity(e.Right, depth+1); err != nil {
			return err
		}
	case *ast.UnaryExpr:
		if err := validateExpressionComplexity(e.Operand, depth+1); err != nil {
			return err
		}
	case *ast.InExpr:
		if err := validateExpressionComplexity(e.Left, depth+1); err != nil {
			return err
		}
		if err := validateExpressionComplexity(e.List, depth+1); err != nil {
			return err
		}
	case *ast.FunctionCall:
		for _, arg := range e.Arguments {
			if err := validateExpressionComplexity(arg, depth+1); err != nil {
				return err
			}
		}
	case *ast.ArrayLiteral:
		if len(e.Elements) > MaxArrayElements {
			return ErrArrayTooLarge
		}
		for _, elem := range e.Elements {
			if err := validateExpressionComplexity(elem, depth+1); err != nil {
				return err
			}
		}
	}

	return nil
}

// Evaluate parses and evaluates a rule expression against the given context
func (e *Engine) Evaluate(expression string, attributes map[string]interface{}) (bool, error) {
	expr, err := e.Parse(expression)
	if err != nil {
		return false, err
	}

	ctx := evaluator.NewContext(attributes)
	return e.evaluator.EvaluateBool(expr, ctx)
}

// EvaluateAST evaluates a pre-parsed AST against the given context
func (e *Engine) EvaluateAST(expr ast.Expression, attributes map[string]interface{}) (bool, error) {
	ctx := evaluator.NewContext(attributes)
	return e.evaluator.EvaluateBool(expr, ctx)
}

// EvaluateValue evaluates an expression and returns any value (not just bool)
func (e *Engine) EvaluateValue(expression string, attributes map[string]interface{}) (interface{}, error) {
	expr, err := e.Parse(expression)
	if err != nil {
		return nil, err
	}

	ctx := evaluator.NewContext(attributes)
	return e.evaluator.Evaluate(expr, ctx)
}

// ClearCache clears the expression cache
func (e *Engine) ClearCache() {
	e.cache.Purge()
}

// CacheSize returns the current cache size
func (e *Engine) CacheSize() int {
	return e.cache.Len()
}
