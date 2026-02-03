package drift

import (
	"context"
	"fmt"

	"github.com/vjranagit/crossplane/internal/provider"
	"github.com/vjranagit/crossplane/internal/state"
)

type DriftDetector struct {
	store     *state.Store
	providers map[string]provider.Provider
}

type DriftResult struct {
	Resource *provider.Resource
	Drifted  bool
	Changes  []provider.Change
}

func NewDetector(store *state.Store, providers map[string]provider.Provider) *DriftDetector {
	return &DriftDetector{
		store:     store,
		providers: providers,
	}
}

// Detect checks all resources for drift from desired state
func (d *DriftDetector) Detect(ctx context.Context) ([]*DriftResult, error) {
	resources, err := d.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list resources: %w", err)
	}

	var results []*DriftResult
	for _, res := range resources {
		result, err := d.detectResource(ctx, res)
		if err != nil {
			return nil, fmt.Errorf("detect drift for %s.%s: %w", res.Type, res.Name, err)
		}
		results = append(results, result)
	}

	return results, nil
}

func (d *DriftDetector) detectResource(ctx context.Context, resource *provider.Resource) (*DriftResult, error) {
	prov, ok := d.providers[resource.Provider]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", resource.Provider)
	}

	// Read current state from provider
	current, err := prov.Read(ctx, resource.ID)
	if err != nil {
		return &DriftResult{
			Resource: resource,
			Drifted:  true,
			Changes: []provider.Change{{
				Path:    "resource",
				Before:  "exists",
				After:   "deleted or inaccessible",
			}},
		}, nil
	}

	// Compare states
	changes := d.compareStates(resource, current)

	return &DriftResult{
		Resource: resource,
		Drifted:  len(changes) > 0,
		Changes:  changes,
	}, nil
}

func (d *DriftDetector) compareStates(desired, actual *provider.Resource) []provider.Change {
	var changes []provider.Change

	// Compare attributes
	for key, desiredVal := range desired.Attributes {
		actualVal, ok := actual.Attributes[key]
		if !ok {
			changes = append(changes, provider.Change{
				Path:   key,
				Before: desiredVal,
				After:  nil,
			})
			continue
		}

		if fmt.Sprintf("%v", desiredVal) != fmt.Sprintf("%v", actualVal) {
			changes = append(changes, provider.Change{
				Path:   key,
				Before: desiredVal,
				After:  actualVal,
			})
		}
	}

	// Check for new attributes in actual state
	for key, actualVal := range actual.Attributes {
		if _, ok := desired.Attributes[key]; !ok {
			changes = append(changes, provider.Change{
				Path:   key,
				Before: nil,
				After:  actualVal,
			})
		}
	}

	return changes
}
