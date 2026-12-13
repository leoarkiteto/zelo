package handlers

import (
	"errors"
	"github.com/leoarkiteto/zelo/internal/shared/httpx"
	"github.com/leoarkiteto/zelo/internal/shared/i18n"
	"net/http"

	"github.com/leoarkiteto/zelo/internal/features/management/services"
	"github.com/leoarkiteto/zelo/internal/features/management/templates"
	"github.com/leoarkiteto/zelo/internal/shared/model"
	"github.com/leoarkiteto/zelo/internal/shared/pagination"
	"github.com/leoarkiteto/zelo/internal/shared/templates/molecules"
)

func (h *Handler) rolesGET(w http.ResponseWriter, r *http.Request) {
	data, err := h.rolesData(r, "")
	if err != nil {
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "roles.error.load"), http.StatusInternalServerError)
		return
	}
	httpx.Render(w, r, templates.RolesPage(data))
}

func (h *Handler) rolesAssign(w http.ResponseWriter, r *http.Request) {
	h.changeRole(w, r, true)
}

func (h *Handler) rolesRevoke(w http.ResponseWriter, r *http.Request) {
	h.changeRole(w, r, false)
}

func (h *Handler) changeRole(w http.ResponseWriter, r *http.Request, grant bool) {
	sess := httpx.CurrentSession(r)
	caller := httpx.CurrentUser(r)
	targetID := r.FormValue("user_id")
	role := model.Role(r.FormValue("role"))
	if !role.Valid() {
		h.renderRolesWithError(w, r, i18n.T(i18n.LanguageFrom(r.Context()), "roles.error.unknown_role"))
		return
	}
	var err error
	if grant {
		err = h.deps.RoleService.GrantRole(r.Context(), caller.ID, targetID, sess.CondominiumID, role)
	} else {
		err = h.deps.RoleService.RevokeRole(r.Context(), caller.ID, targetID, sess.CondominiumID, role)
	}
	switch {
	case errors.Is(err, services.ErrNotSyndic):
		h.renderRolesWithError(w, r, i18n.T(i18n.LanguageFrom(r.Context()), "roles.error.not_syndic"))
	case errors.Is(err, services.ErrTargetNotOwner):
		h.renderRolesWithError(w, r, i18n.T(i18n.LanguageFrom(r.Context()), "roles.error.syndic_owner"))
	case errors.Is(err, services.ErrTenantNotEligible):
		h.renderRolesWithError(w, r, i18n.T(i18n.LanguageFrom(r.Context()), "roles.error.tenant_not_eligible"))
	case err != nil:
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "roles.error.change"), http.StatusInternalServerError)
	default:
		http.Redirect(w, r, rolesPath, http.StatusSeeOther)
	}
}

func (h *Handler) renderRolesWithError(w http.ResponseWriter, r *http.Request, message string) {
	data, err := h.rolesData(r, message)
	if err != nil {
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "roles.error.load"), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusBadRequest)
	httpx.Render(w, r, templates.RolesPage(data))
}

func (h *Handler) rolesData(r *http.Request, message string) (templates.RolesPageData, error) {
	sess := httpx.CurrentSession(r)
	shell, err := httpx.ShellData(r, h.deps.Roles, rolesPath)
	if err != nil {
		return templates.RolesPageData{}, err
	}
	rows, err := h.deps.Roles.ListUsersWithRoles(r.Context(), sess.CondominiumID)
	if err != nil {
		return templates.RolesPageData{}, err
	}
	locale := i18n.LanguageFrom(r.Context())
	pageRows, page := pagination.Slice(rows, pagination.Parse(r.URL.Query().Get("page")))
	views := make([]templates.UserRoleView, 0, len(pageRows))
	for _, row := range pageRows {
		roles := make([]string, 0, len(row.Roles))
		for _, role := range row.Roles {
			roles = append(roles, string(role))
		}
		views = append(views, templates.UserRoleView{
			UserID: row.UserID,
			Email:  row.Email,
			Roles:  roles,
		})
	}
	// Pagination uses the fixed list path: this builder also serves POST error
	// re-renders, whose r.URL.Path is a POST-only route.
	return templates.RolesPageData{
		Shell:      shell,
		Locale:     locale,
		CSRF:       sess.CSRFToken,
		Users:      views,
		Pagination: molecules.PaginationFrom(locale, page, rolesPath, r.URL.Query(), "page"),
		Error:      message,
	}, nil
}
