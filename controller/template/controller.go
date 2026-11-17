// Package template contains the controllers for template configuration.
package template

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/aymerick/raymond"
	"github.com/domahidizoltan/zhero/controller"
	"github.com/domahidizoltan/zhero/domain/schema"
	tpl_domain "github.com/domahidizoltan/zhero/domain/template"
	"github.com/domahidizoltan/zhero/template"
	tpl "github.com/domahidizoltan/zhero/template"
	"github.com/gin-gonic/gin"
)

type Controller struct {
	templateSvc tpl_domain.Service
	schemaSvc   schema.Service
}

func NewController(templateSvc tpl_domain.Service, schemaSvc schema.Service) Controller {
	return Controller{
		templateSvc: templateSvc,
		schemaSvc:   schemaSvc,
	}
}

func (tc *Controller) Edit(c *gin.Context) {
	// Determine if global or schema template
	class := c.Param("class")
	var identifier, secondaryIdentifier string
	var isSchema bool

	if class != "" {
		isSchema = true
		identifier = class
		secondaryIdentifier = "schema"
	} else {
		identifier = "global"
		secondaryIdentifier = ""
	}

	// Load template config
	config, err := tc.templateSvc.GetByIdentifier(c.Request.Context(), identifier, secondaryIdentifier)
	if err != nil {
		controller.InternalServerError(c, "failed to load template config", err)
		return
	}

	// If no config exists, pre-populate with built-in index.hbs
	templateContent := ""
	metaJSON := ""
	enabled := false

	if config != nil {
		templateContent = config.Template
		metaJSON = config.Meta
		enabled = config.Enabled
	} else {
		// Read built-in index.hbs
		indexBytes, err := template.Load("index.hbs")
		if err != nil {
			controller.InternalServerError(c, "failed to read template file", err)
			return
		}
		if indexBytes != nil {
			templateContent = string(indexBytes)
		}
	}

	// Parse meta JSON for form fields
	var metaForm map[string]any
	if metaJSON != "" {
		_ = json.Unmarshal([]byte(metaJSON), &metaForm)
	}

	ctx := map[string]any{
		"isSchema":            isSchema,
		"schemaName":          class,
		"identifier":          identifier,
		"secondaryIdentifier": secondaryIdentifier,
		"templateContent":     templateContent,
		"meta":                metaForm,
		"enabled":             enabled,
	}

	body, err := tpl.AdminTemplateEdit.Exec(ctx)
	if err != nil {
		controller.TemplateRenderError(c, err)
		return
	}

	title := "Global Template"
	if isSchema {
		title = "Template: " + class
	}

	output, err := AdminIndex(c, Content{
		Title: title,
		Body:  raymond.SafeString(body),
	})
	if err != nil {
		controller.TemplateRenderError(c, err)
		return
	}

	c.Data(http.StatusOK, gin.MIMEHTML, []byte(output))
}

func (tc *Controller) Save(c *gin.Context) {
	class := c.Param("class")
	var identifier, secondaryIdentifier string

	if class != "" {
		identifier = class
		secondaryIdentifier = "schema"
	} else {
		identifier = "global"
		secondaryIdentifier = ""
	}

	// Get form values
	templateContent := c.PostForm("template_content")
	enabled := c.PostForm("enabled") == "on"

	// Validate template has required placeholders
	if !strings.Contains(templateContent, "{{meta}}") || !strings.Contains(templateContent, "{{body}}") {
		controller.BadRequest(c, "template must contain {{meta}} and {{body}} placeholders", nil)
		return
	}

	// Build meta JSON
	meta := map[string]any{
		"title":         c.PostForm("meta_title"),
		"description":   c.PostForm("meta_description"),
		"ogTitle":       c.PostForm("meta_og_title"),
		"ogDescription": c.PostForm("meta_og_description"),
		"rating":        c.PostForm("meta_rating"),
		"robots":        strings.Split(c.PostForm("meta_robots"), ","),
	}

	// Filter empty robots
	filteredRobots := make([]string, 0)
	for _, r := range meta["robots"].([]string) {
		r = strings.TrimSpace(r)
		if r != "" {
			filteredRobots = append(filteredRobots, r)
		}
	}
	meta["robots"] = filteredRobots

	metaJSON, err := json.Marshal(meta)
	if err != nil {
		controller.InternalServerError(c, "failed to marshal meta", err)
		return
	}

	config := &tpl_domain.TemplateConfig{
		Identifier:          identifier,
		SecondaryIdentifier: secondaryIdentifier,
		Template:            templateContent,
		Meta:                string(metaJSON),
		Enabled:             enabled,
	}

	err = tc.templateSvc.Save(c.Request.Context(), config)
	if err != nil {
		controller.InternalServerError(c, "failed to save template config", err)
		return
	}

	// Redirect back to edit page
	redirectURL := "/admin/template"
	if class != "" {
		redirectURL = "/admin/template/schema/" + class
	}
	c.Redirect(http.StatusSeeOther, redirectURL)
}
