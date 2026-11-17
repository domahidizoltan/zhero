// Package template is for collecting template files
package template

import (
	"embed"

	"github.com/aymerick/raymond"
)

const admin = "admin/"

var (
	//go:embed admin/*
	//go:embed *.css *.hbs *.js
	//go:embed paging/*
	templates embed.FS

	AdminIndex = mustParse(admin + "index.hbs")

	AdminEditMetaPartial = mustParse(admin + "meta/edit.partial.hbs")

	AdminPageMain            = mustParse(admin + "page/main.hbs")
	AdminPageList            = mustParse(admin + "page/list.hbs")
	AdminPageEdit            = mustParse(admin + "page/edit.hbs")
	AdminPageSearchReference = mustParse(admin + "page/search-reference.hbs")

	AdminSchemaorgSearch              = mustParse(admin + "schemaorg/search.hbs")
	AdminSchemaorgEdit                = mustParse(admin + "schemaorg/edit.hbs")
	AdminSchemaorgEditPropertyPartial = mustParse(admin + "schemaorg/edit-property.partial.hbs")

	AdminTemplateEdit = mustParse(admin + "template/edit.hbs")

	AdminAssets = map[string][]byte{
		"/index.js":               mustLoad(admin + "index.js"),
		"/page/page.js":           mustLoad(admin + "page/page.js"),
		"/schemaorg/schemaorg.js": mustLoad(admin + "schemaorg/schemaorg.js"),
		"/template/template.js":   mustLoad(admin + "template/template.js"),
	}

	Index             = mustParse("index.hbs")
	PageNotFound      = mustParse("page_not_found.hbs")
	PaginationPartial = mustParse("paging/pagination.partial.hbs")

	Assets = map[string][]byte{
		"/index.js":  mustLoad("index.js"),
		"/index.css": mustLoad("index.css"),
	}
)

func mustParse(filename string) *raymond.Template {
	data := mustLoad(filename)
	return raymond.MustParse(string(data))
}

func mustLoad(filename string) []byte {
	data, err := templates.ReadFile(filename)
	if err != nil {
		panic("failed to read template file: " + err.Error())
	}
	return data
}

func RegisterPartials() {
	AdminSchemaorgEdit.RegisterPartialTemplate("editProperty", AdminSchemaorgEditPropertyPartial)
	AdminPageEdit.RegisterPartialTemplate("editMeta", AdminEditMetaPartial)
	AdminTemplateEdit.RegisterPartialTemplate("editMeta", AdminEditMetaPartial)
	raymond.RegisterPartialTemplate("pagination", PaginationPartial)
}

func Load(filename string) ([]byte, error) {
	return templates.ReadFile(filename)
}
