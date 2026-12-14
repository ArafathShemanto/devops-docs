// Package apidocs serves the API's Swagger page at /docs/ (only when
// DOCS_ENABLED=true). The page is made from comments: after changing an
//
//	@-comment	on a handler, run swag init again (see README.md).
package apidocs

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "shopapi/docs" // the spec swag init wrote; importing it registers it
)

type Module struct{}

func (Module) Register(mux *http.ServeMux) {
	// /docs/ shows the page, /docs/doc.json is the spec it reads.
	mux.Handle("GET /docs/", httpSwagger.Handler(httpSwagger.URL("/docs/doc.json")))
}
