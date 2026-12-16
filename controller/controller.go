// Package controller collects common controller level functions
package controller

import (
	"context"
	"net/http"
	"regexp"

	"github.com/aymerick/raymond"
	"github.com/domahidizoltan/zhero/domain/schema"
	"github.com/domahidizoltan/zhero/pkg/paging"
	"github.com/domahidizoltan/zhero/pkg/session"
	"github.com/domahidizoltan/zhero/template"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

var (
	RefPattern      = regexp.MustCompile(`#ZHERO#([^#]+)#\{([^}]*)\}#`)
	ShortRefPattern = regexp.MustCompile(`#ref(\d+)`)
)

type UserFacingPageRenderer interface {
	Render(schemaMeta schema.SchemaMeta, data map[string]any) (string, error)
}

type UserFacingPageListRenderer interface {
	UserFacingPageRenderer
	List(schemaMeta schema.SchemaMeta, data []map[string]any, paging paging.Meta) (string, error)
}

// BodyBuilder is the interface for building page body content.
// Implemented by dynamicpage.Controller and used by template controller for seeding.
type BodyBuilder interface {
	BuildBody(ctx context.Context, class string, viewKind string, pageMeta map[string]any, dataFn func(schema.SchemaMeta) map[string]any) (string, map[string]any, error)
}

// Content holds the data for rendering admin pages via AdminIndex
type Content struct {
	Title    string
	Body     raymond.SafeString
	ErrorMsg string
	FlashMsg string
}

func TemplateRenderError(c *gin.Context, err error) {
	InternalServerError(c, "failed to render template", err)
}

func BadRequest(c *gin.Context, msg string, err error) {
	log.Error().
		Err(err).
		Str("status", "BadRequest").
		Msg(msg)
	c.String(http.StatusBadRequest, msg)
}

func InternalServerError(c *gin.Context, msg string, err error) {
	log.Error().
		Err(err).
		Str("status", "InternalServerError").
		Msg(msg)
	c.String(http.StatusInternalServerError, msg)
}

// AdminIndex renders the admin page shell with the given content.
// Moved here from controller/template to break import cycle.
func AdminIndex(c *gin.Context, content Content) (string, error) {
	handleFlash(c, &content)
	output, err := template.AdminIndex.Exec(content)
	if err != nil {
		log.Error().Err(err).Msg("error rendering template")
		return "", err
	}
	return output, nil
}

func handleFlash(c *gin.Context, content *Content) {
	if len(content.FlashMsg) != 0 {
		if err := session.SetFlash(c, content.FlashMsg); err != nil {
			log.Error().Err(err).Msg("failed to save flash message")
		}
		content.FlashMsg = ""
	} else {
		var err error
		content.FlashMsg, err = session.GetFlash(c)
		if err != nil {
			log.Error().Err(err).Msg("failed to update flash session")
		}
	}
}
