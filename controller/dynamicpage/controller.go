// Package dynamicpage contains the controllers for dynamic page rendering
package dynamicpage

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/aymerick/raymond"
	"github.com/domahidizoltan/zhero/controller"
	ctrl_template "github.com/domahidizoltan/zhero/controller/template"
	"github.com/domahidizoltan/zhero/domain/page"
	"github.com/domahidizoltan/zhero/domain/schema"
	template_domain "github.com/domahidizoltan/zhero/domain/template"
	"github.com/domahidizoltan/zhero/pkg/collection"
	"github.com/domahidizoltan/zhero/pkg/paging"
	"github.com/domahidizoltan/zhero/pkg/url"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type Controller struct {
	dynamicPageRdr controller.UserFacingPageListRenderer
	schemaSvc      schema.Service
	pageSvc        page.Service
	templateSvc    template_domain.Service
}

func NewController(pageRenderer controller.UserFacingPageListRenderer, schemaSvc schema.Service, pageSvc page.Service, templateSvc template_domain.Service) Controller {
	return Controller{
		dynamicPageRdr: pageRenderer,
		schemaSvc:      schemaSvc,
		pageSvc:        pageSvc,
		templateSvc:    templateSvc,
	}
}

func (ctrl *Controller) List(c *gin.Context) {
	clsName := c.Param("class")

	pageOpts := paging.RequestToPageOpts(c, "identifier")
	opts := page.ListOptions{
		PageOpts: pageOpts,
	}

	meta, err := ctrl.schemaSvc.GetSchemaMetaByName(c, clsName)
	if err != nil {
		controller.InternalServerError(c, "failed to get schema data", err)
		return
	}

	if meta == nil {
		return
	}

	pages, paging, err := ctrl.pageSvc.List(c, clsName, opts, true)
	if err != nil {
		controller.InternalServerError(c, "failed to list pages", err)
		return
	}

	data := slices.Collect(collection.MapValues(pages, func(p page.Page) map[string]any {
		id, secID := meta.Identifier, meta.SecondaryIdentifier
		ctrl.transformShortRef(c.Request.Context(), p.ListableData, p.References, true)
		return map[string]any{
			id:                   p.Identifier,
			secID:                p.SecondaryIdentifier,
			"listableProperties": p.ListableData,
		}
	}))

	listMeta := map[string]any{} // TODO list page meta
	listMeta["canonicalURL"] = url.Canonical(c.Request)

	// Build list body using the shared builder (view=list for schema-list template)
	body, _, err := ctrl.BuildBody(c.Request.Context(), clsName, "list", listMeta, func(sm schema.SchemaMeta) map[string]any {
		return map[string]any{
			"pages":  data,
			"paging": paging,
			"schema": sm,
		}
	})
	if err != nil {
		controller.InternalServerError(c, "failed to build list body", err)
		return
	}

	// Check if this is an HTMX request for pagination - return only the body
	if c.GetHeader("HX-Request") == "true" {
		c.Data(http.StatusOK, gin.MIMEHTML, []byte(body))
		return
	}

	ctrl_template.WithLayout(c, listMeta, body)
}

func (ctrl *Controller) Page(c *gin.Context) {
	ctrl.LoadPage(c, true)
}

func (ctrl *Controller) LoadPage(c *gin.Context, onlyEnabled bool) {
	if c.Param("skipLoadPage") != "" {
		return
	}
	class := c.Param("class")
	identifier := c.Param("identifier")

	page, err := ctrl.pageSvc.GetPageBySchemaNameAndIdentifier(c, class, identifier, onlyEnabled)
	if err != nil {
		controller.InternalServerError(c, "failed to load page", err)
		return
	}

	if page == nil {
		ctrl_template.PageNotFoundLayout(c)
		return
	}

	dataFn := func(schema.SchemaMeta) map[string]any {
		ctrl.transformShortRef(c.Request.Context(), page.Data, page.References, false)
		return page.Data
	}

	if page.Meta.Title == "" {
		page.Meta.Title = page.SecondaryIdentifier
	}
	if page.Meta.OGTitle == "" {
		page.Meta.OGTitle = page.SecondaryIdentifier
	}
	pageMeta := page.Meta.ToMap()
	pageMeta["canonicalURL"] = url.Canonical(c.Request)

	ctrl.Render(c, class, pageMeta, dataFn)
}

// BuildBody extracts the body-building logic from Render, making it reusable
// for public rendering, previews, and template editing/preview.
// Returns the body HTML string, merged meta, and error.
func (ctrl *Controller) BuildBody(ctx context.Context, class string, viewKind string, pageMeta map[string]any, dataFn func(schema.SchemaMeta) map[string]any) (string, map[string]any, error) {
	schemaMeta, err := ctrl.schemaSvc.GetSchemaMetaByName(ctx, class)
	if err != nil {
		return "", nil, err
	}

	data := dataFn(*schemaMeta)
	data["fieldMeta"] = pageMeta["fieldMeta"]
	if err := ctrl.transformReferences(ctx, data, false); err != nil {
		return "", nil, err
	}

	// Resolve custom template - convert viewKind string to TemplateViewKind
	var templateViewKind template_domain.TemplateViewKind
	switch viewKind {
	case "list":
		templateViewKind = template_domain.TemplateViewList
	default:
		templateViewKind = template_domain.TemplateViewDetail
	}
	templateContent, mergedMeta, err := ctrl.templateSvc.ResolveTemplate(ctx, class, "", templateViewKind)
	if err != nil {
		return "", nil, err
	}

	if len(mergedMeta) > 0 {
		maps.Copy(pageMeta, mergedMeta)
	}

	var body string
	if templateContent != "" {
		// Render stored template with raymond using the page data as context
		// Fallback to dynamic rendering if template parsing fails
		body, err = ctrl.renderTemplate(templateContent, data)
		if err != nil {
			// Log and fallback to built-in dynamic rendering
			log.Warn().Err(err).Str("class", class).Msg("failed to render stored template, falling back to dynamic rendering")
			// body, err = ctrl.dynamicPageRdr.Render(*schemaMeta, data)
			// if err != nil {
			return "", nil, err
			// }
		}
	} else {
		// Use built-in dynamic rendering - choose Render or List based on viewKind
		if viewKind == "list" {
			// For list view, data should contain "pages", "paging", "schema", "baseURL", "htmxTarget"
			pages, _ := data["pages"].([]map[string]any)
			pagingData, _ := data["paging"].(paging.Meta)
			body, err = ctrl.dynamicPageRdr.List(*schemaMeta, pages, pagingData)
		} else {
			body, err = ctrl.dynamicPageRdr.Render(*schemaMeta, data)
		}
		if err != nil {
			return "", nil, err
		}
	}

	return body, pageMeta, nil
}

// renderTemplate renders a Handlebars template with the given data context
func (ctrl *Controller) renderTemplate(templateContent string, data map[string]any) (string, error) {
	tmpl, err := raymond.Parse(templateContent)
	if err != nil {
		return "", err
	}
	return tmpl.Exec(data)
}

// BuildBodyForPreview builds the body for template preview using a draft template
func (ctrl *Controller) BuildBodyForPreview(ctx context.Context, class string, viewKind template_domain.TemplateViewKind, pageMeta map[string]any, dataFn func(schema.SchemaMeta) map[string]any, draftTemplate string) (string, map[string]any, error) {
	schemaMeta, err := ctrl.schemaSvc.GetSchemaMetaByName(ctx, class)
	if err != nil {
		return "", nil, err
	}

	data := dataFn(*schemaMeta)
	data["fieldMeta"] = pageMeta["fieldMeta"]
	if err := ctrl.transformReferences(ctx, data, false); err != nil {
		return "", nil, err
	}

	// Render the draft template with the data
	tmpl, err := raymond.Parse(draftTemplate)
	if err != nil {
		return "", nil, err
	}
	body, err := tmpl.Exec(data)
	if err != nil {
		return "", nil, err
	}
	return body, pageMeta, nil
}

// GetPageSvc returns the page service for preview access
func (ctrl *Controller) GetPageSvc() page.Service {
	return ctrl.pageSvc
}

// TransformShortRefForPreview transforms short references for preview
func (ctrl *Controller) TransformShortRefForPreview(ctx context.Context, data map[string]any, refs []string, disableAllLinks bool) {
	ctrl.transformShortRef(ctx, data, refs, disableAllLinks)
}

func (ctrl *Controller) Render(c *gin.Context, class string, pageMeta map[string]any, dataFn func(schema.SchemaMeta) map[string]any) {
	body, _, err := ctrl.BuildBody(c.Request.Context(), class, "detail", pageMeta, dataFn)
	if err != nil {
		controller.InternalServerError(c, "failed to build page body", err)
		return
	}
	ctrl_template.WithLayout(c, pageMeta, body)
}

func (ctrl *Controller) transformReferences(ctx context.Context, data map[string]any, disableAllLinks bool) error {
	if data == nil {
		return nil
	}

	dataRefs := map[string]string{}
	refs := map[string]string{}
	for k, v := range data {
		if k == "references" {
			continue
		}

		for _, ref := range controller.RefPattern.FindAllStringSubmatch(fmt.Sprintf("%s", v), -1) {
			dataRefs[ref[0]] = ref[1]
			refs[ref[1]] = ref[2]
		}
	}

	refSlice := slices.Collect(maps.Keys(refs))
	results, err := ctrl.pageSvc.ListEnabledRoutesByRef(ctx, refSlice)
	if err != nil {
		return err
	}

	for k, v := range dataRefs {
		text := v
		var metaObj map[string]string
		if err := json.Unmarshal(fmt.Appendf([]byte{}, "{%s}", refs[v]), &metaObj); err != nil {
			return err
		}
		if lt, found := metaObj["linkText"]; found && lt != "" {
			text = lt
		}

		pg, found := results[v]
		if disableAllLinks || !found || !pg.IsEnabled {
			dataRefs[k] = text
		} else {
			route := "/" + v
			if pg.Route != "" {
				route = pg.Route
			}
			dataRefs[k] = fmt.Sprintf("<a href=\"%s\" alt=\"%s\">%s</a>", route, metaObj["altText"], metaObj["linkText"])
		}
	}

	data["references"] = dataRefs

	return nil
}

func (ctrl *Controller) transformShortRef(ctx context.Context, data map[string]any, refs []string, disableAllLinks bool) {
	for k, v := range data {
		if vStr, ok := v.(string); ok {
			for _, match := range controller.ShortRefPattern.FindAllStringSubmatch(vStr, -1) {
				idx, err := strconv.Atoi(match[1])
				if err != nil {
					log.Err(err).Strs("match", match).Msg("failed to parse shortref index")
					continue
				}

				vStr = strings.ReplaceAll(vStr, match[0], refs[idx])
			}
			v = vStr
		}
		data[k] = v
	}
	if err := ctrl.transformReferences(ctx, data, disableAllLinks); err != nil {
		log.Err(err).Msg("failed to transform references")
	}
}
