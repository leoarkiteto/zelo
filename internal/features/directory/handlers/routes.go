package handlers

import (
	"net/http"

	"github.com/leoarkiteto/zelo/internal/shared/middleware"
	"github.com/leoarkiteto/zelo/internal/shared/model"
)

// List paths, shared with the pagination links built by the handlers so a
// POST error re-render links back to the GET list route.
const (
	directoryPath  = "/directory"
	categoriesPath = "/directory/categories"
)

// RegisterRoutes registers the service directory routes on mux.
func RegisterRoutes(mux *http.ServeMux, deps Deps) {
	h := &Handler{deps: deps}

	syndicOnly := middleware.RequireRole(deps.Roles, deps.Audit, model.RoleSyndic)
	memberOnly := middleware.RequireRole(
		deps.Roles,
		deps.Audit,
		model.RoleOwner,
		model.RoleTenant,
		model.RoleSyndic,
	)

	mux.Handle(
		"GET "+directoryPath,
		middleware.RequireAuth(memberOnly(http.HandlerFunc(h.directoryGET))),
	)
	mux.Handle(
		"GET /directory/new",
		middleware.RequireAuth(memberOnly(http.HandlerFunc(h.directoryNewGET))),
	)
	mux.Handle(
		"POST "+directoryPath,
		middleware.RequireAuth(memberOnly(http.HandlerFunc(h.directoryCreatePOST))),
	)
	mux.Handle(
		"GET /directory/{id}/edit",
		middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.directoryEditGET))),
	)
	mux.Handle(
		"POST /directory/{id}/edit",
		middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.directoryEditPOST))),
	)
	mux.Handle(
		"GET /directory/{id}/delete",
		middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.directoryDeleteConfirmGET))),
	)
	mux.Handle(
		"POST /directory/{id}/delete",
		middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.directoryDeletePOST))),
	)
	mux.Handle(
		"GET "+categoriesPath,
		middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.categoriesGET))),
	)
	mux.Handle(
		"POST "+categoriesPath,
		middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.categoriesCreatePOST))),
	)
	mux.Handle(
		"POST /directory/categories/{id}/rename",
		middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.categoriesRenamePOST))),
	)
	mux.Handle(
		"POST /directory/categories/{id}/deactivate",
		middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.categoriesDeactivatePOST))),
	)
}
