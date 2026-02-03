package provider

import (
	"context"
	"encoding/json"
	"time"
)

type Provider interface {
	Name() string
	Plan(ctx context.Context, config, state *Resource) (*Plan, error)
	Apply(ctx context.Context, plan *Plan) (*Resource, error)
	Destroy(ctx context.Context, resource *Resource) error
	Read(ctx context.Context, id string) (*Resource, error)
}

type Resource struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	Provider   string                 `json:"provider"`
	Name       string                 `json:"name"`
	Config     json.RawMessage        `json:"config"`
	State      json.RawMessage        `json:"state"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
	Attributes map[string]interface{} `json:"-"`
}

type Plan struct {
	Resource *Resource
	Current  *Resource
	Desired  *Resource
	Action   Action
	Changes  []Change
}

type Action string

const (
	ActionCreate  Action = "create"
	ActionUpdate  Action = "update"
	ActionDelete  Action = "delete"
	ActionNoOp    Action = "noop"
	ActionReplace Action = "replace"
)

type Change struct {
	Path   string      `json:"path"`
	Before interface{} `json:"before"`
	After  interface{} `json:"after"`
}

type Config struct {
	Providers map[string]*ProviderConfig
	Resources []*ResourceConfig
}

type ProviderConfig struct {
	Name   string
	Alias  string
	Config map[string]interface{}
}

type ResourceConfig struct {
	Type       string
	Name       string
	Provider   string
	Attributes map[string]interface{}
	DependsOn  []string
}
