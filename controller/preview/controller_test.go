package preview

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/domahidizoltan/zhero/controller"
	"github.com/domahidizoltan/zhero/controller/dynamicpage"
	"github.com/domahidizoltan/zhero/domain/page"
	"github.com/domahidizoltan/zhero/domain/schema"
	template_domain "github.com/domahidizoltan/zhero/domain/template"
	"github.com/domahidizoltan/zhero/pkg/session"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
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

func setupSchemaMetaMock(schemaMetaRepo *schema.MockschemaMetaRepo) {
	schemaMetaRepo.EXPECT().GetByClassName(gomock.Any(), "Article").
		Return(&schema.SchemaMeta{
			Name:                "Article",
			Identifier:          "id",
			SecondaryIdentifier: "headline",
			Properties: []schema.Property{
				{Name: "id", Type: "Text", Mandatory: true, Searchable: false, Listable: false, Order: 0},
				{Name: "headline", Type: "Text", Mandatory: true, Searchable: true, Listable: true, Order: 1},
				{Name: "body", Type: "Text", Mandatory: true, Searchable: true, Listable: false, Order: 2},
				{Name: "author", Type: "Text", Mandatory: false, Searchable: true, Listable: true, Order: 3},
				{Name: "datePublished", Type: "Date", Mandatory: false, Searchable: true, Listable: false, Order: 4},
			},
		}, nil).AnyTimes()
}

func setupTemplateRepoMock(templateRepo *template_domain.MockTemplateRepo) {
	templateRepo.EXPECT().GetByIdentifier(gomock.Any(), "Article", "schema").
		Return(nil, nil).AnyTimes()
}

func setupBodyRendererRenderMock(bodyRenderer *controller.MockUserFacingPageListRenderer) {
	bodyRenderer.EXPECT().Render(gomock.Any(), gomock.Any()).
		Return("<h1>test</h1>", nil).AnyTimes()
}

func setupBodyRendererListMock(bodyRenderer *controller.MockUserFacingPageListRenderer) {
	bodyRenderer.EXPECT().List(gomock.Any(), gomock.Any(), gomock.Any()).
		Return("<ul><li>Test</li></ul>", nil).AnyTimes()
}

func setupPageRepoListEnabledRoutesByRef(pageRepo *page.MockpageRepo) {
	pageRepo.EXPECT().ListEnabledRoutesByRef(gomock.Any(), gomock.Any()).
		Return(map[string]page.Page{}, nil).AnyTimes()
}

func createTestController(t *testing.T, mockCtrl *gomock.Controller, templateRepo *template_domain.MockTemplateRepo, schemaMetaRepo *schema.MockschemaMetaRepo, pageRepo *page.MockpageRepo, routeSvc *page.MockrouteSvc, bodyRenderer *controller.MockUserFacingPageListRenderer) Controller {
	schemaProvider := schema.NewMockschemaProvider(mockCtrl)

	schemaSvc := schema.NewService(schemaMetaRepo, schemaProvider)
	pageSvc := page.NewService(pageRepo, routeSvc)
	templateSvc := template_domain.NewService(templateRepo)

	dynamicPageCtrl := dynamicpage.NewController(bodyRenderer, schemaSvc, pageSvc, templateSvc)
	ctrl := NewController(dynamicPageCtrl)

	return ctrl
}

func createTestControllerWithMocks(t *testing.T) (Controller, *gomock.Controller) {
	mockCtrl := gomock.NewController(t)

	templateRepo := template_domain.NewMockTemplateRepo(mockCtrl)
	schemaMetaRepo := schema.NewMockschemaMetaRepo(mockCtrl)
	routeSvc := page.NewMockrouteSvc(mockCtrl)
	bodyRenderer := controller.NewMockUserFacingPageListRenderer(mockCtrl)
	pageRepo := page.NewMockpageRepo(mockCtrl)

	setupSchemaMetaMock(schemaMetaRepo)
	setupTemplateRepoMock(templateRepo)
	setupBodyRendererRenderMock(bodyRenderer)
	setupPageRepoListEnabledRoutesByRef(pageRepo)

	ctrl := createTestController(t, mockCtrl, templateRepo, schemaMetaRepo, pageRepo, routeSvc, bodyRenderer)

	return ctrl, mockCtrl
}

func TestTemplatePreview_WithPageIdentifier(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	templateRepo := template_domain.NewMockTemplateRepo(mockCtrl)
	schemaMetaRepo := schema.NewMockschemaMetaRepo(mockCtrl)
	pageRepo := page.NewMockpageRepo(mockCtrl)
	routeSvc := page.NewMockrouteSvc(mockCtrl)
	bodyRenderer := controller.NewMockUserFacingPageListRenderer(mockCtrl)

	pageRepo.EXPECT().GetPageBySchemaNameAndIdentifier(gomock.Any(), "Article", "page-123", false).
		Return(&page.Page{
			SchemaName:          "Article",
			Identifier:          "page-123",
			SecondaryIdentifier: "Test Article",
			Data: map[string]any{
				"id":       "page-123",
				"headline": "Test Article",
				"body":     "Article body content",
				"author":   "John Doe",
			},
			References: []string{},
			Meta: page.PageMeta{
				Title: "Test Article",
			},
			IsEnabled: true,
		}, nil)

	setupPageRepoListEnabledRoutesByRef(pageRepo)
	setupSchemaMetaMock(schemaMetaRepo)
	setupTemplateRepoMock(templateRepo)
	setupBodyRendererRenderMock(bodyRenderer)

	ctrl := createTestController(t, mockCtrl, templateRepo, schemaMetaRepo, pageRepo, routeSvc, bodyRenderer)

	templateContent := `<h1>{{headline}}</h1><p>{{body}}</p><small>By {{author}}</small>`
	req := httptest.NewRequest(http.MethodPost, "/preview/template",
		strings.NewReader(`{"template_content": "`+templateContent+`", "schema_name": "Article", "view_kind": "page", "identifier": "page-123"}`))
	req.Header.Set("Content-Type", "application/json")

	w := runHandlerWithReq(ctrl.TemplatePreview, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "Test Article")
	assert.Contains(t, body, "Article body content")
	assert.Contains(t, body, "John Doe")
}

func TestTemplatePreview_WithoutIdentifier_UsesSampleValues(t *testing.T) {
	ctrl, mockCtrl := createTestControllerWithMocks(t)
	defer mockCtrl.Finish()

	templateContent := `<h1>{{headline}}</h1><p>{{body}}</p><small>By {{author}}</small>`
	req := httptest.NewRequest(http.MethodPost, "/preview/template",
		strings.NewReader(`{"template_content": "`+templateContent+`", "schema_name": "Article", "view_kind": "page"}`))
	req.Header.Set("Content-Type", "application/json")

	w := runHandlerWithReq(ctrl.TemplatePreview, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "Sample headline")
	assert.Contains(t, body, "Sample body")
	assert.Contains(t, body, "Sample author")
}

func TestTemplatePreview_ListViewKind(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	templateRepo := template_domain.NewMockTemplateRepo(mockCtrl)
	schemaMetaRepo := schema.NewMockschemaMetaRepo(mockCtrl)
	routeSvc := page.NewMockrouteSvc(mockCtrl)
	bodyRenderer := controller.NewMockUserFacingPageListRenderer(mockCtrl)
	pageRepo := page.NewMockpageRepo(mockCtrl)

	setupSchemaMetaMock(schemaMetaRepo)
	setupTemplateRepoMock(templateRepo)
	setupBodyRendererListMock(bodyRenderer)
	setupPageRepoListEnabledRoutesByRef(pageRepo)

	ctrl := createTestController(t, mockCtrl, templateRepo, schemaMetaRepo, pageRepo, routeSvc, bodyRenderer)

	templateContent := `<ul>{{#each pages}}<li>{{this.headline}}</li>{{/each}}</ul>`
	req := httptest.NewRequest(http.MethodPost, "/preview/template",
		strings.NewReader(`{"template_content": "`+templateContent+`", "schema_name": "Article", "view_kind": "list"}`))
	req.Header.Set("Content-Type", "application/json")

	w := runHandlerWithReq(ctrl.TemplatePreview, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	// List view should have schema in data
	assert.Contains(t, body, "Article")
}

func TestTemplatePreview_ValidatesTemplateSyntax(t *testing.T) {
	// Test invalid template - unclosed block - validation fails before calling schema
	ctrl, mockCtrl := createTestControllerWithMocks(t)
	defer mockCtrl.Finish()

	invalidTemplate := `{{#if headline}}Title{{/if`
	req := httptest.NewRequest(http.MethodPost, "/preview/template",
		strings.NewReader(`{"template_content": "`+invalidTemplate+`", "schema_name": "Article"}`))
	req.Header.Set("Content-Type", "application/json")

	w := runHandlerWithReq(ctrl.TemplatePreview, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "template validation failed")
}

func TestTemplatePreview_RequiresTemplateContentAndSchemaName(t *testing.T) {
	ctrl, mockCtrl := createTestControllerWithMocks(t)
	defer mockCtrl.Finish()

	// Missing template_content
	req := httptest.NewRequest(http.MethodPost, "/preview/template",
		strings.NewReader(`{"schema_name": "Article"}`))
	req.Header.Set("Content-Type", "application/json")

	w := runHandlerWithReq(ctrl.TemplatePreview, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "template_content and schema_name are required")

	// Missing schema_name
	req2 := httptest.NewRequest(http.MethodPost, "/preview/template",
		strings.NewReader(`{"template_content": "{{headline}}"}`))
	req2.Header.Set("Content-Type", "application/json")

	w2 := runHandlerWithReq(ctrl.TemplatePreview, req2)

	assert.Equal(t, http.StatusBadRequest, w2.Code)
	assert.Contains(t, w2.Body.String(), "template_content and schema_name are required")
}

func TestSampleValueForProperty(t *testing.T) {
	ctrl, mockCtrl := createTestControllerWithMocks(t)
	defer mockCtrl.Finish()

	tests := []struct {
		name     string
		propType string
		propName string
		expected string
	}{
		{"Text type", "Text", "headline", "Sample headline"},
		{"URL type", "URL", "url", "Sample url"},
		{"TextObject type", "TextObject", "description", "Sample description"},
		{"Number type", "Number", "count", "42"},
		{"Integer type", "Integer", "quantity", "42"},
		{"Boolean type", "Boolean", "active", "true"},
		{"Date type", "Date", "datePublished", "2024-01-15"},
		{"DateTime type", "DateTime", "updatedAt", "2024-01-15"},
		{"Unknown type", "GeoCoordinates", "location", "Sample value"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prop := schema.Property{Name: tt.propName, Type: tt.propType}
			result := ctrl.sampleValueForProperty(prop)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTemplatePreview_FormDataBinding(t *testing.T) {
	ctrl, mockCtrl := createTestControllerWithMocks(t)
	defer mockCtrl.Finish()

	templateContent := `<h1>{{headline}}</h1>`
	req := makeTestReq(http.MethodPost, map[string]string{
		"template_content": templateContent,
		"schema_name":      "Article",
		"view_kind":        "page",
	})

	w := runHandlerWithReq(ctrl.TemplatePreview, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "Sample headline")
}

func TestTemplatePreview_RendersWithLayout(t *testing.T) {
	ctrl, mockCtrl := createTestControllerWithMocks(t)
	defer mockCtrl.Finish()

	templateContent := `<h1>{{headline}}</h1>`
	req := httptest.NewRequest(http.MethodPost, "/preview/template",
		strings.NewReader(`{"template_content": "`+templateContent+`", "schema_name": "Article"}`))
	req.Header.Set("Content-Type", "application/json")

	w := runHandlerWithReq(ctrl.TemplatePreview, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	// Should contain the public layout (nav, etc.)
	assert.Contains(t, body, "My Awesome Page")
	assert.Contains(t, body, "<nav>")
	assert.Contains(t, body, "Sample headline")
}
