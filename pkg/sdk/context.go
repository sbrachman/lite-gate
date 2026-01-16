package sdk

import (
	"github.com/litegate/lite-gate/internal/evaluation"
)

// EvalContext provides entity context for flag evaluation.
// It supports multiple entities (e.g., user, tenant, device).
type EvalContext struct {
	Entities map[string]ContextEntity `json:"entities"`
}

// ContextEntity represents a single entity's context (e.g. a specific user or tenant)
type ContextEntity struct {
	Key        string                 `json:"key"`
	Attributes map[string]interface{} `json:"attributes,omitempty"`
}

// NewContext creates a new evaluation context for a 'user' entity.
// This preserves the most common use pattern.
func NewContext(userKey string) *EvalContext {
	return &EvalContext{
		Entities: map[string]ContextEntity{
			"user": {
				Key:        userKey,
				Attributes: make(map[string]interface{}),
			},
		},
	}
}

// NewMultiContext creates an empty evaluation context for adding various entities manually.
func NewMultiContext() *EvalContext {
	return &EvalContext{
		Entities: make(map[string]ContextEntity),
	}
}

// WithEntity adds an entity to the context. E.g. WithEntity("tenant", "org-123", nil)
func (c *EvalContext) WithEntity(kind, key string, attributes map[string]interface{}) *EvalContext {
	if attributes == nil {
		attributes = make(map[string]interface{})
	}
	c.Entities[kind] = ContextEntity{
		Key:        key,
		Attributes: attributes,
	}
	return c
}

// WithAttribute adds an attribute to the 'user' entity. (Backward compatibility helper)
func (c *EvalContext) WithAttribute(key string, value interface{}) *EvalContext {
	if user, ok := c.Entities["user"]; ok {
		user.Attributes[key] = value
		c.Entities["user"] = user
	}
	return c
}

// WithAttributes adds multiple attributes to the 'user' entity.
func (c *EvalContext) WithAttributes(attrs map[string]interface{}) *EvalContext {
	if user, ok := c.Entities["user"]; ok {
		for k, v := range attrs {
			user.Attributes[k] = v
		}
		c.Entities["user"] = user
	}
	return c
}

// WithEmail sets the email attribute for the 'user' entity.
func (c *EvalContext) WithEmail(email string) *EvalContext {
	return c.WithAttribute("email", email)
}

// WithCountry sets the country attribute for the 'user' entity.
func (c *EvalContext) WithCountry(country string) *EvalContext {
	return c.WithAttribute("country", country)
}

// WithName sets the name attribute for the 'user' entity.
func (c *EvalContext) WithName(name string) *EvalContext {
	return c.WithAttribute("name", name)
}

// ToEvaluationContext converts the SDK context to the internal evaluation context
func (c *EvalContext) ToEvaluationContext() *evaluation.EvaluationContext {
	if c == nil {
		return nil
	}

	entities := make(map[string]evaluation.EntityContext)
	for kind, entity := range c.Entities {
		entities[kind] = evaluation.EntityContext{
			Key:        entity.Key,
			Attributes: entity.Attributes,
		}
	}

	return &evaluation.EvaluationContext{
		Entities: entities,
	}
}
