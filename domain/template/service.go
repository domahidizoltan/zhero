// Package template manages the template configuration.
package template

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aymerick/raymond"
	"github.com/domahidizoltan/zhero/domain/page"
	"github.com/domahidizoltan/zhero/pkg/database"
	"github.com/rs/zerolog/log"
)

type Service struct {
	repo TemplateRepo
}

func NewService(repo TemplateRepo) Service {
	return Service{repo: repo}
}

// GetByIdentifier fetches a template config by identifier
func (s Service) GetByIdentifier(ctx context.Context, identifier, secondaryIdentifier string) (*TemplateConfig, error) {
	return s.repo.GetByIdentifier(ctx, identifier, secondaryIdentifier)
}

// Save persists a template config
func (s Service) Save(ctx context.Context, config *TemplateConfig) error {
	return database.InTx(ctx, func(ctx context.Context) error {
		return s.repo.Save(ctx, config)
	})
}

// ResolveTemplate resolves the template for a given schema, identifier, and view kind.
// Resolution order: page template → schema template (detail or list) → built-in (empty string).
func (s Service) ResolveTemplate(ctx context.Context, schemaName, identifier string, viewKind TemplateViewKind) (string, map[string]any, error) {
	// 1. Try page template (if identifier provided)
	if identifier != "" {
		content, meta, err := s.getTemplateByKey(ctx, identifier, schemaName)
		if err != nil {
			return "", nil, err
		}
		if content != "" {
			return content, meta, nil
		}
	}

	// 2. Try schema template
	schemaKey := s.schemaSecondaryIdentifier(viewKind)
	content, meta, err := s.getTemplateByKey(ctx, schemaName, schemaKey)
	if err != nil {
		return "", nil, err
	}
	if content != "" {
		return content, meta, nil
	}

	// 3. No custom template - return empty to signal fallback to built-in
	return "", nil, nil
}

// schemaSecondaryIdentifier returns the secondary_identifier for the given view kind
func (s Service) schemaSecondaryIdentifier(viewKind TemplateViewKind) string {
	switch viewKind {
	case TemplateViewList:
		return "list"
	default:
		return "page"
	}
}

// getTemplateByKey fetches and validates a template by identifier and secondary_identifier.
// Returns ("", nil, nil) if no template exists or is disabled.
// Returns error if template content is invalid (fails raymond parse).
func (s Service) getTemplateByKey(ctx context.Context, schemaName, identifier string) (string, map[string]any, error) {
	conf, err := s.repo.GetByIdentifier(ctx, schemaName, identifier)
	if err != nil {
		log.Error().Err(err).
			Str("schemaName", schemaName).
			Str("identifier", identifier).
			Msg("failed to get template config")
		return "", nil, err
	}

	if conf == nil || !conf.Enabled {
		return "", nil, nil
	}

	// Validate template is parseable by raymond
	if err := s.validateTemplate(conf.Template); err != nil {
		log.Error().Err(err).
			Str("schemaName", schemaName).
			Str("identifier", identifier).
			Msg("stored template validation failed")
		return "", nil, err
	}

	// Parse meta if present
	var meta map[string]any
	if conf.Meta != "" {
		var pageMeta page.PageMeta
		if err := json.Unmarshal([]byte(conf.Meta), &pageMeta); err != nil {
			log.Error().Err(err).
				Str("schemaName", schemaName).
				Str("identifier", identifier).
				Msg("failed to unmarshal template meta")
		} else {
			meta = pageMeta.ToMap()
		}
	}

	return conf.Template, meta, nil
}

// validateTemplate checks that the template content is valid Handlebars syntax
func (s Service) validateTemplate(content string) error {
	if content == "" {
		return nil
	}
	// Try to compile with raymond - this validates syntax
	_, err := raymond.Parse(content)
	if err != nil {
		return fmt.Errorf("template validation failed: %w", err)
	}
	return nil
}
