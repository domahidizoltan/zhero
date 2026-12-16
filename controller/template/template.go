// Package template is to define common templates
package template

import (
	"net/http"

	"github.com/aymerick/raymond"
	"github.com/domahidizoltan/zhero/controller"
	"github.com/domahidizoltan/zhero/template"
	"github.com/gin-gonic/gin"
)

func WithLayout(c *gin.Context, meta map[string]any, body string) {
	hbCtx := map[string]any{"meta": meta, "body": raymond.SafeString(body)}
	content, err := template.Index.Exec(hbCtx)
	if err != nil {
		controller.TemplateRenderError(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html", []byte(content))
}

func PageNotFoundLayout(c *gin.Context) {
	content, err := template.PageNotFound.Exec(nil)
	if err != nil {
		controller.TemplateRenderError(c, err)
		return
	}
	WithLayout(c, nil, content)
}
