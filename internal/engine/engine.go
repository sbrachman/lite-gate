package engine

import (
	"fmt"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/litegate/lite-gate/internal/engine/ast"
	"github.com/litegate/lite-gate/internal/engine/evaluator"
	"github.com/litegate/lite-gate/internal/engine/lexer"
	"github.com/litegate/lite-gate/internal/engine/parser"
)

const defaultCacheSize = 10000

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

	// Cache the result (LRU handles eviction automatically)
	e.cache.Add(expression, expr)

	return expr, nil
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
