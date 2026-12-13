package handlers

import (
	"net/http"

	"github.com/leoarkiteto/zelo/internal/shared/middleware"
	"github.com/leoarkiteto/zelo/internal/shared/model"
)

// List paths shared by route registration, redirects and pagination links.
const (
	rolesPath       = "/roles"
	invitationsPath = "/invitations"
)

// RegisterRoutes registers the syndic-only management routes on mux.
func RegisterRoutes(mux *http.ServeMux, deps Deps) {
	h := &Handler{deps: deps}

	syndicOnly := middleware.RequireRole(deps.Roles, deps.Audit, model.RoleSyndic)

	mux.Handle("GET "+invitationsPath, middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.invitationsGET))))
	mux.Handle("POST "+invitationsPath, middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.invitationsPOST))))
	mux.Handle("POST "+invitationsPath+"/{id}/revoke", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.invitationsRevoke))))
	mux.Handle("GET "+rolesPath, middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.rolesGET))))
	mux.Handle("POST "+rolesPath+"/assign", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.rolesAssign))))
	mux.Handle("POST "+rolesPath+"/revoke", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.rolesRevoke))))
	mux.Handle("GET /condominium/settings", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.settingsGET))))
	mux.Handle("POST /condominium/settings", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.settingsPOST))))
	mux.Handle("GET /condominium/units", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.unitsGET))))
	mux.Handle("GET /condominium/units/new", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.unitsNewGET))))
	mux.Handle("POST /condominium/units", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.unitsPOST))))
	mux.Handle("GET /condominium/units/{id}/edit", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.unitsEditGET))))
	mux.Handle("POST /condominium/units/{id}/edit", middleware.RequireAuth(syndicOnly(http.HandlerFunc(h.unitsEditPOST))))
}
