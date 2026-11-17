// Package template manages the template configuration.
package template

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/domahidizoltan/zhero/domain/page"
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
	return s.repo.Save(ctx, config)
}

func (s Service) ResolveTemplate(ctx context.Context, schemaName, identifier string) (string, map[string]any, error) {
	// Determine which template to use (priority: schema > global > built-in)
	var templateContent string
	var mergedMeta *page.PageMeta
	var err error

	// use global template if enabled
	templateContent, mergedMeta, err = s.getMetaAndTemplate(ctx, "global", "")
	if err != nil {
		return "", nil, err
	}

	// use schema template if enabled

	templateContent, mergedMeta, err = s.getMetaAndTemplate(ctx, schemaName, "schema")
	if err != nil {
		return "", nil, err
	}

	// If no custom template, return empty to signal fallback to built-in
	if templateContent == "" {
		return "", mergedMeta.ToMap(), nil
	}

	// Validate template has required placeholders
	if !strings.Contains(templateContent, "{{meta}}") || !strings.Contains(templateContent, "{{body}}") {
		return "", nil, fmt.Errorf("template must contain {{meta}} and {{body}} placeholders")
	}

	return templateContent, mergedMeta.ToMap(), nil
}

func (s Service) getMetaAndTemplate(ctx context.Context, identifier, secondaryIdentifier string) (string, *page.PageMeta, error) {
	// Fetch template config
	conf, err := s.repo.GetByIdentifier(ctx, identifier, secondaryIdentifier)
	if err != nil {
		log.Error().Err(err).
			Str("identifier", identifier).
			Str("secondaryIdentifier", secondaryIdentifier).
			Msg("failed to get template config")
		return "", nil, err
	}

	// Merge template meta if enabled
	if conf == nil || !conf.Enabled {
		return "", nil, nil
	}

	if conf.Meta == "" {
		return "", nil, nil
	}

	var templateContent string
	var mergedMeta page.PageMeta

	var gm page.PageMeta
	if err := json.Unmarshal([]byte(conf.Meta), &gm); err != nil {
		log.Error().Err(err).
			Str("identifier", identifier).
			Str("secondaryIdentifier", secondaryIdentifier).
			Msg("failed to unmarshal template meta")
	} else {
		mergedMeta = page.MergeMeta(page.PageMeta{}, gm, page.PageMeta{})
	}

	templateContent = conf.Template

	return templateContent, &mergedMeta, nil
}
