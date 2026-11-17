// Package page manages the schema pages.
package page

import (
	"errors"
	"fmt"
	"maps"
)

const (
	// Recommended length limits for SEO meta fields
	TitleMaxLength         = 60
	DescriptionMaxLength   = 160
	OGTitleMaxLength       = 60
	OGDescriptionMaxLength = 300
)

var (
	ErrMissingTitle         = errors.New("title is required")
	ErrMissingDescription   = errors.New("description is required")
	ErrTitleTooLong         = fmt.Errorf("title exceeds %d characters", TitleMaxLength)
	ErrDescriptionTooLong   = fmt.Errorf("description exceeds %d characters", DescriptionMaxLength)
	ErrOGTitleTooLong       = fmt.Errorf("OG title exceeds %d characters", OGTitleMaxLength)
	ErrOGDescriptionTooLong = fmt.Errorf("OG description exceeds %d characters", OGDescriptionMaxLength)
)

// ValidateMeta validates the meta fields for SEO best practices
func ValidateMeta(meta PageMeta) error {
	if meta.Title == "" {
		return ErrMissingTitle
	}
	if len(meta.Title) > TitleMaxLength {
		return ErrTitleTooLong
	}
	if meta.Description == "" {
		return ErrMissingDescription
	}
	if len(meta.Description) > DescriptionMaxLength {
		return ErrDescriptionTooLong
	}
	if meta.OGTitle != "" && len(meta.OGTitle) > OGTitleMaxLength {
		return ErrOGTitleTooLong
	}
	if meta.OGDescription != "" && len(meta.OGDescription) > OGDescriptionMaxLength {
		return ErrOGDescriptionTooLong
	}
	return nil
}

// MergeMeta merges meta fields with priority: page > schema > global
func MergeMeta(page, schema, global PageMeta) PageMeta {
	result := global

	// Schema overrides global
	overrideMetas(&result, &schema)

	// Page overrides schema/global
	overrideMetas(&result, &page)

	return result
}

func overrideMetas(dst, src *PageMeta) {
	if src.Title != "" {
		dst.Title = src.Title
	}
	if src.Description != "" {
		dst.Description = src.Description
	}
	if src.OGTitle != "" {
		dst.OGTitle = src.OGTitle
	}
	if src.OGDescription != "" {
		dst.OGDescription = src.OGDescription
	}
	if src.Rating != "" {
		dst.Rating = src.Rating
	}
	if len(src.Robots) > 0 {
		dst.Robots = src.Robots
	}
	if src.FieldMeta != nil {
		if dst.FieldMeta == nil {
			dst.FieldMeta = make(map[string]string)
		}
		maps.Copy(dst.FieldMeta, src.FieldMeta)
	}
}
