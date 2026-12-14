package product

import (
	"net/http"

	"shopapi/internal/rbac"
)

func (h *Handler) Register(mux *http.ServeMux) {
	canWrite := h.auth.RequirePermission(rbac.ProductWrite)

	mux.HandleFunc("GET /api/v1/products", h.list)       // anyone
	mux.HandleFunc("GET /api/v1/products/{slug}", h.get) // anyone
	mux.HandleFunc("POST /api/v1/products", canWrite(h.create))
	mux.HandleFunc("PUT /api/v1/products/{id}", canWrite(h.update))
	mux.HandleFunc("DELETE /api/v1/products/{id}", h.auth.RequirePermission(rbac.ProductDelete)(h.delete))
	mux.HandleFunc("PATCH /api/v1/products/{id}/stock", h.auth.RequirePermission(rbac.StockWrite)(h.setStock))
	mux.HandleFunc("POST /api/v1/products/{id}/images", canWrite(h.addImage))
	mux.HandleFunc("DELETE /api/v1/products/{id}/images/{image_id}", canWrite(h.deleteImage))
}
