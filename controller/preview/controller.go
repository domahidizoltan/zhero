// Package preview contains the controllers for the page previews
package preview

import (
	"github.com/aymerick/raymond"
	"github.com/domahidizoltan/zhero/controller"
	"github.com/domahidizoltan/zhero/controller/adminpage"
	"github.com/domahidizoltan/zhero/controller/dynamicpage"
	ctrl_template "github.com/domahidizoltan/zhero/controller/template"
	schema_domain "github.com/domahidizoltan/zhero/domain/schema"
	template_domain "github.com/domahidizoltan/zhero/domain/template"
	"github.com/domahidizoltan/zhero/pkg/url"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type Controller struct {
	dynamicPageCtrl dynamicpage.Controller
}

func NewController(
	dynamicPageCtrl dynamicpage.Controller,
) Controller {
	return Controller{
		dynamicPageCtrl,
	}
}

func (ctrl *Controller) LoadPage(c *gin.Context) {
	ctrl.dynamicPageCtrl.LoadPage(c, false)
}

func (ctrl *Controller) InFlightPage(c *gin.Context) {
	class := c.Param("class")

	dto := adminpage.PageDtoFrom(nil)
	dto.EnhanceFromForm(c)

	dataFn := func(meta schema_domain.SchemaMeta) map[string]any {
		data := dto.ToMap()
		for _, prop := range meta.Properties {
			data[prop.Name] = c.PostForm("field-" + prop.Name)
		}
		return data
	}

	pageMeta := dto.Meta.ToMap()
	pageMeta["canonicalURL"] = url.Canonical(c.Request)
	ctrl.dynamicPageCtrl.Render(c, class, pageMeta, dataFn)
}

// TemplatePreview handles POST /preview/template for previewing draft templates
func (ctrl *Controller) TemplatePreview(c *gin.Context) {
	var req struct {
		TemplateContent string `json:"template_content" form:"template_content"`
		SchemaName      string `json:"schema_name" form:"schema_name"`
		ViewKind        string `json:"view_kind" form:"view_kind"`
		Identifier      string `json:"identifier" form:"identifier"`
	}

	if err := c.ShouldBind(&req); err != nil {
		controller.BadRequest(c, "invalid request", err)
		return
	}

	if req.TemplateContent == "" || req.SchemaName == "" {
		controller.BadRequest(c, "template_content and schema_name are required", nil)
		return
	}

	// Validate template syntax
	_, err := raymond.Parse(req.TemplateContent)
	if err != nil {
		controller.BadRequest(c, "template validation failed: "+err.Error(), nil)
		return
	}

	// Determine view kind
	var viewKind template_domain.TemplateViewKind
	switch req.ViewKind {
	case "list":
		viewKind = template_domain.TemplateViewList
	case "page":
		viewKind = template_domain.TemplateViewDetail
	default:
		viewKind = template_domain.TemplateViewDetail
	}

	// Build data for preview
	var dataFn func(schema_domain.SchemaMeta) map[string]any
	var pageMeta map[string]any

	if req.Identifier != "" && req.ViewKind == "page" {
		// Preview for a specific page - use its data
		page, err := ctrl.dynamicPageCtrl.GetPageSvc().GetPageBySchemaNameAndIdentifier(c.Request.Context(), req.SchemaName, req.Identifier, false)
		if err != nil {
			log.Warn().Err(err).Msg("failed to load page for preview")
		} else if page != nil {
			pageMeta = page.Meta.ToMap()
			dataFn = func(sm schema_domain.SchemaMeta) map[string]any {
				ctrl.dynamicPageCtrl.TransformShortRefForPreview(c.Request.Context(), page.Data, page.References, false)
				return page.Data
			}
		}
	}

	if dataFn == nil {
		// Fallback: generate sample data based on schema
		dataFn = func(sm schema_domain.SchemaMeta) map[string]any {
			data := map[string]any{}
			for _, prop := range sm.Properties {
				data[prop.Name] = ctrl.sampleValueForProperty(prop)
			}
			return data
		}
		pageMeta = map[string]any{
			"canonicalURL": "http://example.com",
		}
	}

	// Build body using dynamic controller's BuildBody
	renderedBody, _, err := ctrl.dynamicPageCtrl.BuildBodyForPreview(c.Request.Context(), req.SchemaName, viewKind, pageMeta, dataFn, req.TemplateContent)
	if err != nil {
		controller.InternalServerError(c, "failed to build preview body", err)
		return
	}

	ctrl_template.WithLayout(c, pageMeta, renderedBody)
}

// sampleValueForProperty generates a sample value for a schema property
func (ctrl *Controller) sampleValueForProperty(prop schema_domain.Property) string {
	switch prop.Type {
	case "Text", "URL", "TextObject":
		return "Sample " + prop.Name
	case "Number", "Integer":
		return "42"
	case "Boolean":
		return "true"
	case "Date", "DateTime":
		return "2024-01-15"
	default:
		return "Sample value"
	}
}
