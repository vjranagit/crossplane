package validation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/vjranagit/crossplane/internal/provider"
)

type Validator struct{}

func NewValidator() *Validator {
	return &Validator{}
}

type ValidationError struct {
	Resource string
	Field    string
	Message  string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s.%s: %s", e.Resource, e.Field, e.Message)
}

func (v *Validator) Validate(cfg *provider.Config) []error {
	var errors []error

	for name, prov := range cfg.Providers {
		if err := v.validateProvider(name, prov); err != nil {
			errors = append(errors, err...)
		}
	}

	for _, res := range cfg.Resources {
		if err := v.validateResource(res); err != nil {
			errors = append(errors, err...)
		}
	}

	if err := v.validateDependencies(cfg); err != nil {
		errors = append(errors, err...)
	}

	return errors
}

func (v *Validator) validateProvider(name string, prov *provider.ProviderConfig) []error {
	var errors []error

	if name == "" {
		errors = append(errors, &ValidationError{
			Resource: "provider",
			Field:    "name",
			Message:  "provider name cannot be empty",
		})
	}

	switch name {
	case "aws":
		if _, ok := prov.Config["region"]; !ok {
			errors = append(errors, &ValidationError{
				Resource: fmt.Sprintf("provider.%s", name),
				Field:    "region",
				Message:  "AWS provider requires region configuration",
			})
		}
	case "helm":
		// Helm provider config is optional
	default:
		errors = append(errors, &ValidationError{
			Resource: fmt.Sprintf("provider.%s", name),
			Field:    "name",
			Message:  fmt.Sprintf("unknown provider type: %s", name),
		})
	}

	return errors
}

func (v *Validator) validateResource(res *provider.ResourceConfig) []error {
	var errors []error

	if res.Type == "" {
		errors = append(errors, &ValidationError{
			Resource: res.Name,
			Field:    "type",
			Message:  "resource type cannot be empty",
		})
		return errors
	}

	if res.Name == "" {
		errors = append(errors, &ValidationError{
			Resource: res.Type,
			Field:    "name",
			Message:  "resource name cannot be empty",
		})
		return errors
	}

	nameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !nameRegex.MatchString(res.Name) {
		errors = append(errors, &ValidationError{
			Resource: res.Name,
			Field:    "name",
			Message:  "resource name must contain only letters, numbers, hyphens, and underscores",
		})
	}

	switch res.Type {
	case "aws_instance":
		if _, ok := res.Attributes["ami"]; !ok {
			errors = append(errors, &ValidationError{
				Resource: fmt.Sprintf("%s.%s", res.Type, res.Name),
				Field:    "ami",
				Message:  "aws_instance requires ami attribute",
			})
		}
		if _, ok := res.Attributes["instance_type"]; !ok {
			errors = append(errors, &ValidationError{
				Resource: fmt.Sprintf("%s.%s", res.Type, res.Name),
				Field:    "instance_type",
				Message:  "aws_instance requires instance_type attribute",
			})
		}
	case "aws_vpc":
		cidr, ok := res.Attributes["cidr_block"]
		if !ok {
			errors = append(errors, &ValidationError{
				Resource: fmt.Sprintf("%s.%s", res.Type, res.Name),
				Field:    "cidr_block",
				Message:  "aws_vpc requires cidr_block attribute",
			})
		} else {
			cidrStr, ok := cidr.(string)
			if !ok || !isValidCIDR(cidrStr) {
				errors = append(errors, &ValidationError{
					Resource: fmt.Sprintf("%s.%s", res.Type, res.Name),
					Field:    "cidr_block",
					Message:  "invalid CIDR block format",
				})
			}
		}
	case "helm_release":
		if _, ok := res.Attributes["chart"]; !ok {
			errors = append(errors, &ValidationError{
				Resource: fmt.Sprintf("%s.%s", res.Type, res.Name),
				Field:    "chart",
				Message:  "helm_release requires chart attribute",
			})
		}
	}

	return errors
}

func (v *Validator) validateDependencies(cfg *provider.Config) []error {
	var errors []error

	resourceMap := make(map[string]bool)
	for _, res := range cfg.Resources {
		key := fmt.Sprintf("%s.%s", res.Type, res.Name)
		resourceMap[key] = true
	}

	for _, res := range cfg.Resources {
		for _, dep := range res.DependsOn {
			if !resourceMap[dep] {
				errors = append(errors, &ValidationError{
					Resource: fmt.Sprintf("%s.%s", res.Type, res.Name),
					Field:    "depends_on",
					Message:  fmt.Sprintf("dependency not found: %s", dep),
				})
			}
		}
	}

	return errors
}

func isValidCIDR(cidr string) bool {
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return false
	}

	ipParts := strings.Split(parts[0], ".")
	if len(ipParts) != 4 {
		return false
	}

	var mask int
	if _, err := fmt.Sscanf(parts[1], "%d", &mask); err != nil || mask < 0 || mask > 32 {
		return false
	}

	return true
}
