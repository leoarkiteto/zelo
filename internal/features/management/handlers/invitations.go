package handlers

import (
	"github.com/leoarkiteto/zelo/internal/shared/httpx"
	"github.com/leoarkiteto/zelo/internal/shared/i18n"
	"net/http"
	"strings"
	"time"

	"github.com/leoarkiteto/zelo/internal/features/management/templates"
	"github.com/leoarkiteto/zelo/internal/shared/model"
	"github.com/leoarkiteto/zelo/internal/shared/pagination"
	"github.com/leoarkiteto/zelo/internal/shared/security"
	"github.com/leoarkiteto/zelo/internal/shared/templates/molecules"
)

func (h *Handler) invitationsGET(w http.ResponseWriter, r *http.Request) {
	data, err := h.invitationsData(r, "")
	if err != nil {
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "invitations.error.load"), http.StatusInternalServerError)
		return
	}
	httpx.Render(w, r, templates.InvitationsPage(data))
}

func (h *Handler) invitationsPOST(w http.ResponseWriter, r *http.Request) {
	sess := httpx.CurrentSession(r)
	u := httpx.CurrentUser(r)

	role := model.Role(r.FormValue("invited_role"))
	if role != model.RoleOwner && role != model.RoleTenant {
		h.renderInvitationsWithError(w, r, i18n.T(i18n.LanguageFrom(r.Context()), "invitations.error.role"))
		return
	}
	rawToken, err := security.NewCSRFToken()
	if err != nil {
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "invitations.error.create"), http.StatusInternalServerError)
		return
	}
	inv := model.Invitation{
		TokenHash:     h.deps.Tokens.HashToken(rawToken),
		CondominiumID: sess.CondominiumID,
		UnitID:        r.FormValue("unit_id"),
		InvitedRole:   role,
		InvitedEmail:  strings.TrimSpace(r.FormValue("invited_email")),
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		CreatedBy:     u.ID,
	}
	if _, err := h.deps.Invitations.CreateInvitation(r.Context(), inv); err != nil {
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "invitations.error.create"), http.StatusInternalServerError)
		return
	}
	data, err := h.invitationsData(r, i18n.T(i18n.LanguageFrom(r.Context()), "invitations.flash.created")+rawToken)
	if err != nil {
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "invitations.error.load"), http.StatusInternalServerError)
		return
	}
	httpx.Render(w, r, templates.InvitationsPage(data))
}

func (h *Handler) invitationsRevoke(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.deps.Invitations.RevokeInvitation(r.Context(), id); err != nil {
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "invitations.error.revoke"), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, invitationsPath, http.StatusSeeOther)
}

func (h *Handler) renderInvitationsWithError(w http.ResponseWriter, r *http.Request, message string) {
	data, err := h.invitationsData(r, "")
	if err != nil {
		http.Error(w, i18n.T(i18n.LanguageFrom(r.Context()), "invitations.error.load"), http.StatusInternalServerError)
		return
	}
	data.Error = message
	w.WriteHeader(http.StatusBadRequest)
	httpx.Render(w, r, templates.InvitationsPage(data))
}

func (h *Handler) invitationsData(r *http.Request, flash string) (templates.InvitationsPageData, error) {
	sess := httpx.CurrentSession(r)
	shell, err := httpx.ShellData(r, h.deps.Roles, invitationsPath)
	if err != nil {
		return templates.InvitationsPageData{}, err
	}
	units, err := h.deps.Units.ListUnitsForCondominium(r.Context(), sess.CondominiumID)
	if err != nil {
		return templates.InvitationsPageData{}, err
	}
	invitations, err := h.deps.Invitations.ListInvitationsForCondominium(r.Context(), sess.CondominiumID)
	if err != nil {
		return templates.InvitationsPageData{}, err
	}
	unitCode := map[string]string{}
	for _, unit := range units {
		unitCode[unit.ID] = unit.Code
	}
	unitOptions := make([]templates.UnitOption, 0, len(units))
	for _, unit := range units {
		unitOptions = append(unitOptions, templates.UnitOption{ID: unit.ID, Code: unit.Code})
	}
	locale := i18n.LanguageFrom(r.Context())
	pageInvs, page := pagination.Slice(invitations, pagination.Parse(r.URL.Query().Get("page")))
	views := make([]templates.InvitationView, 0, len(pageInvs))
	for _, inv := range pageInvs {
		views = append(views, templates.InvitationView{
			ID:        inv.ID,
			UnitCode:  unitCode[inv.UnitID],
			Role:      string(inv.InvitedRole),
			Email:     inv.InvitedEmail,
			Status:    string(inv.Status),
			ExpiresAt: i18n.FormatDate(locale, inv.ExpiresAt),
		})
	}
	// Pagination uses the fixed list path: this builder also serves POST
	// re-renders, whose r.URL.Path is a POST-only route.
	return templates.InvitationsPageData{
		Shell:       shell,
		Locale:      locale,
		CSRF:        sess.CSRFToken,
		Units:       unitOptions,
		Invitations: views,
		Pagination:  molecules.PaginationFrom(locale, page, invitationsPath, r.URL.Query(), "page"),
		Flash:       flash,
	}, nil
}
