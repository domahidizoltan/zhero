// Package template contains the controllers for template configuration.
package template

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/aymerick/raymond"
	"github.com/domahidizoltan/zhero/controller"
	"github.com/domahidizoltan/zhero/domain/schema"
	template_domain "github.com/domahidizoltan/zhero/domain/template"
	tpl "github.com/domahidizoltan/zhero/template"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type validateTemplateRequest struct {
	Template string `json:"template"`
}

type validateTemplateResponse struct {
	Valid bool   `json:"valid"`
	Error string `json:"error,omitempty"`
}

type Controller struct {
	templateSvc template_domain.Service
	schemaSvc   schema.Service
	bodyBuilder controller.BodyBuilder // For BuildBody seeding
}

func NewController(templateSvc template_domain.Service, schemaSvc schema.Service, bodyBuilder controller.BodyBuilder) Controller {
	return Controller{
		templateSvc: templateSvc,
		schemaSvc:   schemaSvc,
		bodyBuilder: bodyBuilder,
	}
}

// EditSchema handles GET /admin/template/schema/:class (detail template)
func (tc *Controller) EditSchema(c *gin.Context) {
	tc.editTemplate(c, string(template_domain.TemplateViewDetail))
}

// EditSchemaList handles GET /admin/template/schema/:class/list (list template)
func (tc *Controller) EditSchemaList(c *gin.Context) {
	tc.editTemplate(c, string(template_domain.TemplateViewList))
}

// editTemplate is the shared handler for schema template editing
func (tc *Controller) editTemplate(c *gin.Context, viewKind string) {
	class := c.Param("class")
	secondaryIdentifier := tc.secondaryIdentifier(viewKind)

	config, err := tc.templateSvc.GetByIdentifier(c.Request.Context(), class, secondaryIdentifier)
	if err != nil {
		controller.InternalServerError(c, "failed to load template config", err)
		return
	}

	templateContent := ""
	enabled := false
	identifier := ""

	schemaMeta, err := tc.schemaSvc.GetSchemaMetaByName(c.Request.Context(), class)
	if err != nil {
		controller.InternalServerError(c, "failed to get schema meta", err)
		return
	}

	propertyNames := []string{}
	for _, prop := range schemaMeta.Properties {
		if prop.Listable {
			propertyNames = append(propertyNames, prop.Name)
		}
	}

	pageTypeField := ""
	if viewKind == string(template_domain.TemplateViewList) {
		pageTypeField = "isSchemaList"
	}

	if config != nil {
		templateContent = config.Template
		enabled = config.Enabled
		identifier = config.Identifier
	} else {
		// Seed from dynamic renderer output
		if schemaMeta != nil {
			// Build body using dynamic renderer (no template, so uses built-in)
			dataFn := func(sm schema.SchemaMeta) map[string]any {
				if viewKind == string(template_domain.TemplateViewList) {
					pages := []map[string]any{}
					for _, prop := range sm.Properties {
						if prop.Listable {
							page := map[string]any{}
							page["identifier"] = "{{identifier}}"
							page[sm.SecondaryIdentifier] = fmt.Sprintf("{{%s}}", sm.SecondaryIdentifier)
							page[prop.Name] = fmt.Sprintf("{{%s}}", prop.Name)
							page["listableProperties"] = map[string]any{
								prop.Name: "{{" + prop.Name + "}}", prop.Name + "_alt": "{{" + prop.Name + "}}",
								"thumbnail": "{{thumbnail}}", "thumbnail_alt": "{{thumbnail}}",
							}
							pages = append(pages, page)
							break
						}
					}
					return map[string]any{"schema": sm, "pages": pages}
				}
				return map[string]any{}
			}
			// Use a minimal pageMeta for seeding
			pageMeta := map[string]any{
				"canonicalURL": "http://example.com",
			}
			body, _, err := tc.bodyBuilder.BuildBody(c.Request.Context(), class, viewKind, pageMeta, dataFn)

			if err != nil {
				log.Warn().Err(err).Msg("failed to build seed body")
			} else {
				lines := strings.Split(body, "\n")
				lines = slices.Insert(lines, 1, "{{#each .}}")
				lines = slices.Insert(lines, len(lines)-1, "{{/each}}")
				templateContent = strings.Join(lines, "\n")
			}
		}
	}

	ctx := map[string]any{
		pageTypeField:     true,
		"schemaName":      class,
		"identifier":      identifier,
		"viewKind":        string(viewKind),
		"templateContent": templateContent,
		"propertyNames":   "{{identifier}} {{" + strings.Join(propertyNames, "}} {{") + "}}",
		"enabled":         enabled,
	}

	body, err := tpl.AdminTemplateEdit.Exec(ctx)
	if err != nil {
		controller.TemplateRenderError(c, err)
		return
	}

	title := "Template: " + class
	if viewKind == string(template_domain.TemplateViewList) {
		title = "List Template: " + class
	}

	output, err := controller.AdminIndex(c, controller.Content{
		Title: title,
		Body:  raymond.SafeString(body),
	})
	if err != nil {
		controller.TemplateRenderError(c, err)
		return
	}

	c.Data(http.StatusOK, gin.MIMEHTML, []byte(output))
}

// EditPage handles GET /admin/template/page/:class/:identifier
func (tc *Controller) EditPage(c *gin.Context) {
	class := c.Param("class")
	identifier := c.Param("identifier")

	// First check for existing page template
	config, err := tc.templateSvc.GetByIdentifier(c.Request.Context(), identifier, class)
	if err != nil {
		controller.InternalServerError(c, "failed to load template config", err)
		return
	}

	templateContent := ""
	enabled := false

	if config != nil {
		templateContent = config.Template
		enabled = config.Enabled
	} else {
		// Seed from schema template if exists and enabled
		schemaConfig, err := tc.templateSvc.GetByIdentifier(c.Request.Context(), class, "schema")
		if err != nil {
			log.Warn().Err(err).Msg("failed to get schema template")
		} else if schemaConfig != nil && schemaConfig.Enabled && schemaConfig.Template != "" {
			templateContent = schemaConfig.Template
		} else {
			// Fallback: seed from dynamic renderer
			schemaMeta, err := tc.schemaSvc.GetSchemaMetaByName(c.Request.Context(), class)
			if err != nil {
				log.Warn().Err(err).Msg("failed to get schema meta")
			} else if schemaMeta != nil {
				pageMeta := map[string]any{"canonicalURL": "http://example.com"}
				dataFn := func(sm schema.SchemaMeta) map[string]any { return map[string]any{} }
				body, _, err := tc.bodyBuilder.BuildBody(c.Request.Context(), class, string(template_domain.TemplateViewDetail), pageMeta, dataFn)
				if err != nil {
					log.Warn().Err(err).Msg("failed to build seed body")
				} else {
					templateContent = body
				}
			}
		}
	}

	ctx := map[string]any{
		"isPage":          true,
		"schemaName":      class,
		"identifier":      identifier,
		"templateContent": templateContent,
		"enabled":         enabled,
	}

	body, err := tpl.AdminTemplateEdit.Exec(ctx)
	if err != nil {
		controller.TemplateRenderError(c, err)
		return
	}

	title := "Page Template: " + class + " / " + identifier

	output, err := controller.AdminIndex(c, controller.Content{
		Title: title,
		Body:  raymond.SafeString(body),
	})
	if err != nil {
		controller.TemplateRenderError(c, err)
		return
	}

	c.Data(http.StatusOK, gin.MIMEHTML, []byte(output))
}

// SaveSchema handles POST /admin/template/schema/:class
func (tc *Controller) SaveSchema(c *gin.Context) {
	tc.saveTemplate(c, string(template_domain.TemplateViewDetail))
}

// SaveSchemaList handles POST /admin/template/schema/:class/list
func (tc *Controller) SaveSchemaList(c *gin.Context) {
	tc.saveTemplate(c, string(string(template_domain.TemplateViewList)))
}

// saveTemplate is the shared handler for schema template saving
func (tc *Controller) saveTemplate(c *gin.Context, viewKind string) {
	class := c.Param("class")
	secondaryIdentifier := tc.secondaryIdentifier(viewKind)

	templateContent := c.PostForm("templateContent")
	enabled := c.PostForm("enabled") == "on"

	// Validate template syntax
	if err := tc.validateTemplate(templateContent); err != nil {
		controller.BadRequest(c, "template validation failed: "+err.Error(), nil)
		return
	}

	config := &template_domain.TemplateConfig{
		SchemaName: class,
		Identifier: secondaryIdentifier,
		Template:   templateContent,
		Meta:       "", // Meta fields removed - meta is page-level
		Enabled:    enabled,
	}

	if err := tc.templateSvc.Save(c.Request.Context(), config); err != nil {
		controller.InternalServerError(c, "failed to save template config", err)
		return
	}

	redirectURL := "/admin/template/schema/" + class
	if viewKind == string(template_domain.TemplateViewList) {
		redirectURL += "/list"
	}
	c.Redirect(http.StatusSeeOther, redirectURL)
}

// SavePage handles POST /admin/template/page/:class/:identifier
func (tc *Controller) SavePage(c *gin.Context) {
	class := c.Param("class")
	identifier := c.Param("identifier")

	templateContent := c.PostForm("template_content")
	enabled := c.PostForm("enabled") == "on"

	// Validate template syntax
	if err := tc.validateTemplate(templateContent); err != nil {
		controller.BadRequest(c, "template validation failed: "+err.Error(), nil)
		return
	}

	// Validate that the page exists and matches the schema
	_, err := tc.templateSvc.GetByIdentifier(c.Request.Context(), identifier, class)
	if err != nil {
		// If no existing page template, we still need to verify the page belongs to the schema
		// For now, allow saving - the schema is passed in the URL
		log.Warn().Err(err).Msg("no existing page template, creating new")
	}

	config := &template_domain.TemplateConfig{
		SchemaName: identifier,
		Identifier: class,
		Template:   templateContent,
		Meta:       "",
		Enabled:    enabled,
	}

	err = tc.templateSvc.Save(c.Request.Context(), config)
	if err != nil {
		controller.InternalServerError(c, "failed to save template config", err)
		return
	}

	redirectURL := "/admin/template/page/" + class + "/" + identifier
	c.Redirect(http.StatusSeeOther, redirectURL)
}

// validateTemplate checks that the template content is valid Handlebars syntax
func (tc *Controller) validateTemplate(content string) error {
	if content == "" {
		return nil
	}
	_, err := raymond.Parse(content)
	if err != nil {
		return err
	}
	return nil
}

// ValidateTemplate handles POST /api/template/validate for client-side validation
func (tc *Controller) ValidateTemplate(c *gin.Context) {
	var req validateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		controller.BadRequest(c, "invalid request", err)
		return
	}

	err := tc.validateTemplate(req.Template)
	if err != nil {
		c.JSON(http.StatusOK, validateTemplateResponse{
			Valid: false,
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, validateTemplateResponse{
		Valid: true,
	})
}

// secondaryIdentifier returns the secondary_identifier for the given view kind
func (tc *Controller) secondaryIdentifier(viewKind string) string {
	switch viewKind {
	case string(template_domain.TemplateViewList):
		return "list"
	default:
		return "page"
	}
}
