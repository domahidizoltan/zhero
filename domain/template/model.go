// Package template manages the template configuration.
package template

import "context"

// TemplateViewKind specifies which template view to resolve
type TemplateViewKind string

const (
	TemplateViewDetail TemplateViewKind = "detail"
	TemplateViewList   TemplateViewKind = "list"
)

type (
	TemplateConfig struct {
		Identifier          string
		SecondaryIdentifier string
		Template            string
		Meta                string
		Enabled             bool
	}

	TemplateRepo interface {
		GetByIdentifier(ctx context.Context, identifier, secondaryIdentifier string) (*TemplateConfig, error)
		Save(ctx context.Context, config *TemplateConfig) error
		List(ctx context.Context) ([]*TemplateConfig, error)
	}

	TemplateResolver interface {
		ResolveTemplate(ctx context.Context, schemaName, identifier string, viewKind TemplateViewKind) (content string, meta map[string]any, err error)
	}
)
