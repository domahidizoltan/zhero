package template

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aymerick/raymond"
	"github.com/domahidizoltan/zhero/controller"
	"github.com/domahidizoltan/zhero/domain/schema"
	template_domain "github.com/domahidizoltan/zhero/domain/template"
	"github.com/domahidizoltan/zhero/pkg/session"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func makeTestReq(method string, form map[string]string) *http.Request {
	var body string
	if form != nil {
		var b strings.Builder
		for k, v := range form {
			if b.Len() > 0 {
				b.WriteString("&")
			}
			b.WriteString(k + "=" + v)
		}
		body = b.String()
	}
	req := httptest.NewRequest(method, "/", strings.NewReader(body))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return req
}

func runHandlerWithReq(handler gin.HandlerFunc, req *http.Request) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	engine := gin.New()
	engine.Use(session.SessionMiddleware())
	engine.Any("/*path", handler)
	engine.ServeHTTP(w, req)
	return w
}

func setupBaseMocks(t *testing.T) (*gomock.Controller, *template_domain.MockTemplateRepo, *schema.MockschemaMetaRepo, *controller.MockBodyBuilder) {
	mockCtrl := gomock.NewController(t)

	templateRepo := template_domain.NewMockTemplateRepo(mockCtrl)
	schemaMetaRepo := schema.NewMockschemaMetaRepo(mockCtrl)
	bodyBuilder := controller.NewMockBodyBuilder(mockCtrl)

	return mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder
}

func setupSchemaMetaMock(schemaMetaRepo *schema.MockschemaMetaRepo, class string) {
	schemaMetaRepo.EXPECT().GetByClassName(gomock.Any(), class).
		Return(&schema.SchemaMeta{
			Name:                class,
			Identifier:          "id",
			SecondaryIdentifier: "headline",
			Properties: []schema.Property{
				{Name: "id", Type: "Text", Mandatory: true, Searchable: false, Listable: false, Order: 0},
				{Name: "headline", Type: "Text", Mandatory: true, Searchable: true, Listable: true, Order: 1},
				{Name: "body", Type: "Text", Mandatory: true, Searchable: true, Listable: false, Order: 2},
				{Name: "author", Type: "Text", Mandatory: false, Searchable: true, Listable: true, Order: 3},
				{Name: "datePublished", Type: "Date", Mandatory: false, Searchable: true, Listable: false, Order: 4},
			},
		}, nil)
}

func setupBodyBuilderMock(bodyBuilder *controller.MockBodyBuilder, class, viewKind, returnBody string) {
	bodyBuilder.EXPECT().BuildBody(gomock.Any(), class, viewKind, gomock.Any(), gomock.Any()).
		Return(returnBody, nil, nil)
}

func createController(mockCtrl *gomock.Controller, templateRepo *template_domain.MockTemplateRepo, schemaMetaRepo *schema.MockschemaMetaRepo, bodyBuilder *controller.MockBodyBuilder) Controller {
	schemaProvider := schema.NewMockschemaProvider(mockCtrl)
	schemaSvc := schema.NewService(schemaMetaRepo, schemaProvider)
	templateSvc := template_domain.NewService(templateRepo)

	return NewController(templateSvc, schemaSvc, bodyBuilder)
}

func TestEditSchema_SeedFromGenerated(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	// No stored template - should call GetByIdentifier returning nil
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "Article", "schema").
		Return(nil, nil)

	setupSchemaMetaMock(schemaMetaRepo, "Article")
	setupBodyBuilderMock(bodyBuilder, "Article", "detail", "<h1>{{headline}}</h1><p>{{body}}</p>")

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	req := makeTestReq(http.MethodGet, nil)
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}}
		ctrl.EditSchema(c)
	}, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "{{headline}}")
	assert.Contains(t, body, "{{body}}")
	assert.Contains(t, body, "Article")
}

func TestEditSchema_StoredTemplateTakesPrecedence(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	storedTemplate := "<h1>STORED: {{headline}}</h1>"
	// Stored template exists - should call GetByIdentifier returning it
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "Article", "schema").
		Return(&template_domain.TemplateConfig{
			Identifier:          "Article",
			SecondaryIdentifier: "schema",
			Template:            storedTemplate,
			Enabled:             true,
		}, nil)

	// Should NOT call schemaMetaRepo or bodyBuilder when stored template exists
	// So we don't set up those expectations

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	req := makeTestReq(http.MethodGet, nil)
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}}
		ctrl.EditSchema(c)
	}, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "STORED: {{headline}}")
	assert.NotContains(t, body, "GENERATED:")
}

func TestEditSchema_DisabledStoredTemplateShowsStoredContent(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	// Disabled stored template
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "Article", "schema").
		Return(&template_domain.TemplateConfig{
			Identifier:          "Article",
			SecondaryIdentifier: "schema",
			Template:            "<h1>DISABLED: {{headline}}</h1>",
			Enabled:             false,
		}, nil)

	// Should NOT call schemaMetaRepo or bodyBuilder when stored template exists
	// So we don't set up those expectations

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	req := makeTestReq(http.MethodGet, nil)
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}}
		ctrl.EditSchema(c)
	}, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "DISABLED: {{headline}}")
	assert.NotContains(t, body, "GENERATED:")
	assert.Contains(t, body, "enabled")
	assert.NotContains(t, body, "checked")
}

func TestSaveSchema_EnableDisableRoundTrip(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	// Save expects Save call
	templateRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	templateContent := "<h1>{{headline}}</h1><p>{{body}}</p>"
	req := makeTestReq(http.MethodPost, map[string]string{
		"template_content": templateContent,
		"enabled":          "on",
	})
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}}
		ctrl.SaveSchema(c)
	}, req)

	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Contains(t, w.Header().Get("Location"), "/admin/template/schema/Article")
}

func TestSaveSchema_ValidationRejectsInvalidHandlebars(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	invalidTemplate := "<h1>{{#if headline}}Title{{/if"
	req := makeTestReq(http.MethodPost, map[string]string{
		"template_content": invalidTemplate,
		"enabled":          "on",
	})
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}}
		ctrl.SaveSchema(c)
	}, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "template validation failed")
}

func TestSaveSchema_AcceptsValidHandlebars(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	templateRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	validTemplate := `<h1>{{headline}}</h1>
{{#if body}}<p>{{body}}</p>{{/if}}
{{#each items}}<li>{{this}}</li>{{/each}}
{{> partial}}`

	req := makeTestReq(http.MethodPost, map[string]string{
		"template_content": validTemplate,
		"enabled":          "on",
	})
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}}
		ctrl.SaveSchema(c)
	}, req)

	assert.Equal(t, http.StatusSeeOther, w.Code)
}

func TestValidateTemplateEndpoint(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	// Test valid template
	req := httptest.NewRequest(http.MethodPost, "/api/template/validate",
		strings.NewReader(`{"template": "<h1>{{headline}}</h1>"}`))
	req.Header.Set("Content-Type", "application/json")
	w := runHandlerWithReq(ctrl.ValidateTemplate, req)

	assert.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"valid":true`)

	// Test invalid template
	req2 := httptest.NewRequest(http.MethodPost, "/api/template/validate",
		strings.NewReader(`{"template": "{{#if headline}}Title{{/if}"}`))
	req2.Header.Set("Content-Type", "application/json")
	w2 := runHandlerWithReq(ctrl.ValidateTemplate, req2)

	assert.Equal(t, http.StatusOK, w2.Code)
	require.Contains(t, w2.Body.String(), `"valid":false`)
}

func TestEditSchemaList_SeedFromGenerated(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	// No stored list template
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "Article", "schema-list").
		Return(nil, nil)

	setupSchemaMetaMock(schemaMetaRepo, "Article")
	setupBodyBuilderMock(bodyBuilder, "Article", "list", "<ul>{{#each pages}}<li>{{this.headline}}</li>{{/each}}</ul>")

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	req := makeTestReq(http.MethodGet, nil)
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}}
		ctrl.EditSchemaList(c)
	}, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "{{#each pages}}")
	assert.Contains(t, body, "List Template: Article")
}

func TestEditPage_SeedFromSchemaTemplate(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	// Schema template exists and enabled
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "Article", "schema").
		Return(&template_domain.TemplateConfig{
			Identifier:          "Article",
			SecondaryIdentifier: "schema",
			Template:            "<h1>SCHEMA: {{headline}}</h1>",
			Enabled:             true,
		}, nil)
	// No page template
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "page-123", "Article").
		Return(nil, nil)

	// Should NOT call schemaMetaRepo or bodyBuilder when schema template exists and enabled

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	req := makeTestReq(http.MethodGet, nil)
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}, {Key: "identifier", Value: "page-123"}}
		ctrl.EditPage(c)
	}, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "SCHEMA: {{headline}}")
	assert.NotContains(t, body, "GENERATED:")
}

func TestEditPage_SeedFromGeneratedWhenNoSchemaTemplate(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	// No schema template
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "Article", "schema").
		Return(nil, nil)
	// No page template
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "page-123", "Article").
		Return(nil, nil)

	setupSchemaMetaMock(schemaMetaRepo, "Article")
	setupBodyBuilderMock(bodyBuilder, "Article", "detail", "<h1>GENERATED: {{headline}}</h1>")

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	req := makeTestReq(http.MethodGet, nil)
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}, {Key: "identifier", Value: "page-123"}}
		ctrl.EditPage(c)
	}, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "GENERATED: {{headline}}")
}

func TestEditPage_StoredPageTemplateTakesPrecedence(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	// Page template exists - takes precedence, so schema template is NOT called
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "page-123", "Article").
		Return(&template_domain.TemplateConfig{
			Identifier:          "page-123",
			SecondaryIdentifier: "Article",
			Template:            "<h1>PAGE: {{headline}}</h1>",
			Enabled:             true,
		}, nil)

	// Should NOT call schemaMetaRepo or bodyBuilder when page template exists

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	req := makeTestReq(http.MethodGet, nil)
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}, {Key: "identifier", Value: "page-123"}}
		ctrl.EditPage(c)
	}, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "PAGE: {{headline}}")
	assert.NotContains(t, body, "SCHEMA:")
	assert.NotContains(t, body, "GENERATED:")
}

func TestSavePage_PersistsTemplate(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	// SavePage first checks for existing page template
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "page-123", "Article").
		Return(nil, nil)
	// Then saves
	templateRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	templateContent := "<h1>MY PAGE: {{headline}}</h1>"
	req := makeTestReq(http.MethodPost, map[string]string{
		"template_content": templateContent,
		"enabled":          "on",
	})
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}, {Key: "identifier", Value: "page-123"}}
		ctrl.SavePage(c)
	}, req)

	assert.Equal(t, http.StatusSeeOther, w.Code)
}

func TestSavePage_ValidationRejectsInvalidHandlebars(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	invalidTemplate := "{{#if headline}}Title{{/if"
	req := makeTestReq(http.MethodPost, map[string]string{
		"template_content": invalidTemplate,
		"enabled":          "on",
	})
	w := runHandlerWithReq(func(c *gin.Context) {
		c.Params = gin.Params{{Key: "class", Value: "Article"}, {Key: "identifier", Value: "page-123"}}
		ctrl.SavePage(c)
	}, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "template validation failed")
}

// TestValidateTemplateFunction tests the internal validateTemplate function
func TestValidateTemplateFunction(t *testing.T) {
	mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder := setupBaseMocks(t)
	defer mockCtrl.Finish()

	ctrl := createController(mockCtrl, templateRepo, schemaMetaRepo, bodyBuilder)

	// Valid template
	err := ctrl.validateTemplate("<h1>{{headline}}</h1>")
	assert.NoError(t, err)

	// Valid with blocks
	err = ctrl.validateTemplate("{{#if headline}}Yes{{else}}No{{/if}}")
	assert.NoError(t, err)

	// Valid with each
	err = ctrl.validateTemplate("{{#each items}}{{this}}{{/each}}")
	assert.NoError(t, err)

	// Empty template is valid
	err = ctrl.validateTemplate("")
	assert.NoError(t, err)

	// Invalid - unclosed block
	err = ctrl.validateTemplate("{{#if headline}}Title{{/if")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Unclosed")

	// Invalid - malformed syntax
	err = ctrl.validateTemplate("{{{{invalid}}}}")
	assert.Error(t, err)
}

// TestRaymondParseability ensures our test templates are actually parseable by raymond
func TestRaymondParseability(t *testing.T) {
	tests := []struct {
		name     string
		template string
		valid    bool
	}{
		{"simple variable", "<h1>{{headline}}</h1>", true},
		{"if block", "{{#if headline}}Yes{{/if}}", true},
		{"if else", "{{#if headline}}Yes{{else}}No{{/if}}", true},
		{"each block", "{{#each items}}{{this}}{{/each}}", true},
		{"nested", "{{#each items}}{{#if this}}<p>{{this}}</p>{{/if}}{{/each}}", true},
		{"partial", "{{> partial}}", true},
		{"unclosed if", "{{#if headline}}Title{{/if", false},
		{"unclosed each", "{{#each items}}{{this}}{{/each", false},
		{"invalid syntax", "{{{{invalid}}}}", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := raymond.Parse(tt.template)
			if tt.valid {
				assert.NoError(t, err, "template should be valid: %s", tt.template)
			} else {
				assert.Error(t, err, "template should be invalid: %s", tt.template)
			}
		})
	}
}
