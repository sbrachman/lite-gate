package evaluator

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/litegate/lite-gate/internal/engine/ast"
)

// Context provides the evaluation context with user attributes
type Context struct {
	attributes map[string]interface{}
}

// NewContext creates a new evaluation context
func NewContext(attributes map[string]interface{}) *Context {
	return &Context{attributes: attributes}
}

// Get retrieves a value from the context by path
func (c *Context) Get(path []string) (interface{}, bool) {
	if len(path) == 0 {
		return nil, false
	}

	var current interface{} = c.attributes

	for _, key := range path {
		switch v := current.(type) {
		case map[string]interface{}:
			val, ok := v[key]
			if !ok {
				return nil, false
			}
			current = val
		default:
			return nil, false
		}
	}

	return current, true
}

// Evaluator evaluates AST expressions against a context
type Evaluator struct{}

// New creates a new Evaluator
func New() *Evaluator {
	return &Evaluator{}
}

// Evaluate evaluates an AST expression and returns the result
func (e *Evaluator) Evaluate(expr ast.Expression, ctx *Context) (interface{}, error) {
	switch node := expr.(type) {
	case *ast.BooleanLiteral:
		return node.Value, nil

	case *ast.StringLiteral:
		return node.Value, nil

	case *ast.NumberLiteral:
		return node.Value, nil

	case *ast.ArrayLiteral:
		result := make([]interface{}, len(node.Elements))
		for i, elem := range node.Elements {
			val, err := e.Evaluate(elem, ctx)
			if err != nil {
				return nil, err
			}
			result[i] = val
		}
		return result, nil

	case *ast.Identifier:
		val, ok := ctx.Get(node.Path)
		if !ok {
			return nil, nil // Return nil for missing attributes
		}
		return val, nil

	case *ast.UnaryExpr:
		return e.evaluateUnary(node, ctx)

	case *ast.BinaryExpr:
		return e.evaluateBinary(node, ctx)

	case *ast.InExpr:
		return e.evaluateIn(node, ctx)

	case *ast.FunctionCall:
		return e.evaluateFunction(node, ctx)

	default:
		return nil, fmt.Errorf("unknown expression type: %T", expr)
	}
}

// EvaluateBool evaluates an expression and returns a boolean result
func (e *Evaluator) EvaluateBool(expr ast.Expression, ctx *Context) (bool, error) {
	result, err := e.Evaluate(expr, ctx)
	if err != nil {
		return false, err
	}

	if b, ok := result.(bool); ok {
		return b, nil
	}

	return false, fmt.Errorf("expression did not evaluate to boolean: %v", result)
}

func (e *Evaluator) evaluateUnary(node *ast.UnaryExpr, ctx *Context) (interface{}, error) {
	operand, err := e.Evaluate(node.Operand, ctx)
	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case ast.NOT:
		if b, ok := operand.(bool); ok {
			return !b, nil
		}
		return nil, fmt.Errorf("NOT operator requires boolean operand, got %T", operand)
	default:
		return nil, fmt.Errorf("unknown unary operator: %v", node.Operator)
	}
}

func (e *Evaluator) evaluateBinary(node *ast.BinaryExpr, ctx *Context) (interface{}, error) {
	// Short-circuit evaluation for AND/OR
	if node.Operator == ast.AND {
		left, err := e.Evaluate(node.Left, ctx)
		if err != nil {
			return nil, err
		}
		leftBool, ok := left.(bool)
		if !ok {
			return nil, fmt.Errorf("AND requires boolean operands, got %T", left)
		}
		if !leftBool {
			return false, nil
		}
		right, err := e.Evaluate(node.Right, ctx)
		if err != nil {
			return nil, err
		}
		rightBool, ok := right.(bool)
		if !ok {
			return nil, fmt.Errorf("AND requires boolean operands, got %T", right)
		}
		return rightBool, nil
	}

	if node.Operator == ast.OR {
		left, err := e.Evaluate(node.Left, ctx)
		if err != nil {
			return nil, err
		}
		leftBool, ok := left.(bool)
		if !ok {
			return nil, fmt.Errorf("OR requires boolean operands, got %T", left)
		}
		if leftBool {
			return true, nil
		}
		right, err := e.Evaluate(node.Right, ctx)
		if err != nil {
			return nil, err
		}
		rightBool, ok := right.(bool)
		if !ok {
			return nil, fmt.Errorf("OR requires boolean operands, got %T", right)
		}
		return rightBool, nil
	}

	// Evaluate both sides for other operators
	left, err := e.Evaluate(node.Left, ctx)
	if err != nil {
		return nil, err
	}

	right, err := e.Evaluate(node.Right, ctx)
	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case ast.EQ:
		return e.compareEqual(left, right), nil
	case ast.NEQ:
		return !e.compareEqual(left, right), nil
	case ast.GT:
		return e.compareNumeric(left, right, func(a, b float64) bool { return a > b })
	case ast.GTE:
		return e.compareNumeric(left, right, func(a, b float64) bool { return a >= b })
	case ast.LT:
		return e.compareNumeric(left, right, func(a, b float64) bool { return a < b })
	case ast.LTE:
		return e.compareNumeric(left, right, func(a, b float64) bool { return a <= b })
	case ast.CONTAINS:
		return e.stringContains(left, right)
	case ast.STARTSWITH:
		return e.stringStartsWith(left, right)
	case ast.ENDSWITH:
		return e.stringEndsWith(left, right)
	default:
		return nil, fmt.Errorf("unknown binary operator: %v", node.Operator)
	}
}

func (e *Evaluator) evaluateIn(node *ast.InExpr, ctx *Context) (interface{}, error) {
	left, err := e.Evaluate(node.Left, ctx)
	if err != nil {
		return nil, err
	}

	list, err := e.Evaluate(node.List, ctx)
	if err != nil {
		return nil, err
	}

	arr, ok := list.([]interface{})
	if !ok {
		return nil, fmt.Errorf("IN requires array on right side, got %T", list)
	}

	for _, item := range arr {
		if e.compareEqual(left, item) {
			return true, nil
		}
	}

	return false, nil
}

func (e *Evaluator) evaluateFunction(node *ast.FunctionCall, ctx *Context) (interface{}, error) {
	switch node.Name {
	case "percent":
		return e.percentFunction(node.Arguments, ctx)
	case "len":
		return e.lenFunction(node.Arguments, ctx)
	case "lower":
		return e.lowerFunction(node.Arguments, ctx)
	case "upper":
		return e.upperFunction(node.Arguments, ctx)
	default:
		return nil, fmt.Errorf("unknown function: %s", node.Name)
	}
}

// percentFunction returns a deterministic percentage (0-100) based on the input
func (e *Evaluator) percentFunction(args []ast.Expression, ctx *Context) (interface{}, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("percent() requires exactly 1 argument")
	}

	val, err := e.Evaluate(args[0], ctx)
	if err != nil {
		return nil, err
	}

	// Convert to string for hashing
	var input string
	switch v := val.(type) {
	case string:
		input = v
	case float64:
		input = fmt.Sprintf("%f", v)
	default:
		input = fmt.Sprintf("%v", v)
	}

	// Hash the input and convert to percentage (0-100)
	hash := sha256.Sum256([]byte(input))
	num := binary.BigEndian.Uint32(hash[:4])
	percentage := float64(num) / float64(^uint32(0)) * 100

	return percentage, nil
}

func (e *Evaluator) lenFunction(args []ast.Expression, ctx *Context) (interface{}, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("len() requires exactly 1 argument")
	}

	val, err := e.Evaluate(args[0], ctx)
	if err != nil {
		return nil, err
	}

	switch v := val.(type) {
	case string:
		return float64(len(v)), nil
	case []interface{}:
		return float64(len(v)), nil
	default:
		return nil, fmt.Errorf("len() requires string or array, got %T", val)
	}
}

func (e *Evaluator) lowerFunction(args []ast.Expression, ctx *Context) (interface{}, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("lower() requires exactly 1 argument")
	}

	val, err := e.Evaluate(args[0], ctx)
	if err != nil {
		return nil, err
	}

	if s, ok := val.(string); ok {
		return strings.ToLower(s), nil
	}
	return nil, fmt.Errorf("lower() requires string, got %T", val)
}

func (e *Evaluator) upperFunction(args []ast.Expression, ctx *Context) (interface{}, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("upper() requires exactly 1 argument")
	}

	val, err := e.Evaluate(args[0], ctx)
	if err != nil {
		return nil, err
	}

	if s, ok := val.(string); ok {
		return strings.ToUpper(s), nil
	}
	return nil, fmt.Errorf("upper() requires string, got %T", val)
}

func (e *Evaluator) compareEqual(left, right interface{}) bool {
	// Handle nil
	if left == nil && right == nil {
		return true
	}
	if left == nil || right == nil {
		return false
	}

	// Try numeric comparison
	leftNum, leftIsNum := toFloat64(left)
	rightNum, rightIsNum := toFloat64(right)
	if leftIsNum && rightIsNum {
		return leftNum == rightNum
	}

	// String comparison
	leftStr, leftIsStr := left.(string)
	rightStr, rightIsStr := right.(string)
	if leftIsStr && rightIsStr {
		return leftStr == rightStr
	}

	// Boolean comparison
	leftBool, leftIsBool := left.(bool)
	rightBool, rightIsBool := right.(bool)
	if leftIsBool && rightIsBool {
		return leftBool == rightBool
	}

	return false
}

func (e *Evaluator) compareNumeric(left, right interface{}, cmp func(a, b float64) bool) (interface{}, error) {
	leftNum, leftOk := toFloat64(left)
	rightNum, rightOk := toFloat64(right)

	if !leftOk || !rightOk {
		return nil, fmt.Errorf("numeric comparison requires numbers, got %T and %T", left, right)
	}

	return cmp(leftNum, rightNum), nil
}

func (e *Evaluator) stringContains(left, right interface{}) (interface{}, error) {
	leftStr, leftOk := left.(string)
	rightStr, rightOk := right.(string)

	if !leftOk || !rightOk {
		return nil, fmt.Errorf("CONTAINS requires strings, got %T and %T", left, right)
	}

	return strings.Contains(leftStr, rightStr), nil
}

func (e *Evaluator) stringStartsWith(left, right interface{}) (interface{}, error) {
	leftStr, leftOk := left.(string)
	rightStr, rightOk := right.(string)

	if !leftOk || !rightOk {
		return nil, fmt.Errorf("STARTSWITH requires strings, got %T and %T", left, right)
	}

	return strings.HasPrefix(leftStr, rightStr), nil
}

func (e *Evaluator) stringEndsWith(left, right interface{}) (interface{}, error) {
	leftStr, leftOk := left.(string)
	rightStr, rightOk := right.(string)

	if !leftOk || !rightOk {
		return nil, fmt.Errorf("ENDSWITH requires strings, got %T and %T", left, right)
	}

	return strings.HasSuffix(leftStr, rightStr), nil
}

func toFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
