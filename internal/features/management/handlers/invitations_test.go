package handlers

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/leoarkiteto/zelo/internal/shared/middleware"
	"github.com/leoarkiteto/zelo/internal/shared/model"
)

type memInvitations struct{ invs []model.Invitation }

func (m *memInvitations) CreateInvitation(context.Context, model.Invitation) (string, error) {
	return "new", nil
}
func (m *memInvitations) RevokeInvitation(context.Context, string) error { return nil }
func (m *memInvitations) ListInvitationsForCondominium(context.Context, string) ([]model.Invitation, error) {
	return m.invs, nil
}

func invitationsRouter(n int) http.Handler {
	var invs []model.Invitation
	for i := 1; i <= n; i++ {
		invs = append(invs, model.Invitation{
			ID:           fmt.Sprintf("inv%02d", i),
			InvitedRole:  model.RoleTenant,
			InvitedEmail: fmt.Sprintf("guest%02d@example.com", i),
			Status:       model.InvitationPending,
			ExpiresAt:    time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		})
	}
	deps := Deps{
		Roles:       &fakeRoles{roles: []model.Role{model.RoleSyndic}},
		Audit:       &fakeAudit{},
		Invitations: &memInvitations{invs: invs},
		Units:       &memUnits{},
	}
	mux := http.NewServeMux()
	RegisterRoutes(mux, deps)
	user := model.User{ID: "u1", Email: "syndic@example.com", Status: model.UserStatusActive}
	sess := model.Session{TokenHash: "th", UserID: "u1", CondominiumID: "c1", CSRFToken: "x"}
	var root http.Handler = mux
	root = middleware.WithLocale(root)
	return middleware.WithUser(fakeSessionReader{sess: sess}, fakeUserLoader{u: user})(root)
}

func TestInvitationsGETPaginatesInMemory(t *testing.T) {
	r := invitationsRouter(25)

	body := html.UnescapeString(do(r, http.MethodGet, "/invitations", nil).Body.String())
	if got := strings.Count(body, "guest"); got != 20 {
		t.Errorf("page 1 rows = %d, want 20", got)
	}
	if !strings.Contains(body, "guest20@example.com") || strings.Contains(body, "guest21@example.com") {
		t.Errorf("page 1 should list guest01..guest20 only")
	}
	if !strings.Contains(body, `href="/invitations?page=2" data-pagination="next"`) {
		t.Errorf("page 1 missing next link /invitations?page=2")
	}

	body = html.UnescapeString(do(r, http.MethodGet, "/invitations?page=2", nil).Body.String())
	if got := strings.Count(body, "guest"); got != 5 {
		t.Errorf("page 2 rows = %d, want 5", got)
	}
	if !strings.Contains(body, "guest21@example.com") || !strings.Contains(body, "guest25@example.com") || strings.Contains(body, "guest20@example.com") {
		t.Errorf("page 2 should list guest21..guest25 only")
	}
}

// The revoke handler never re-renders the list (it redirects on success and
// returns a plain-text 500 on error), so the POST re-render that must link to
// the GET list path is POST /invitations with an invalid role.
func TestInvitationsPOSTRerenderLinksToListPath(t *testing.T) {
	r := invitationsRouter(25)
	rec := do(r, http.MethodPost, "/invitations", url.Values{"invited_role": {"not-a-role"}})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	body := html.UnescapeString(rec.Body.String())
	if !strings.Contains(body, "guest20@example.com") || strings.Contains(body, "guest21@example.com") {
		t.Errorf("re-render should list guest01..guest20 only")
	}
	if !strings.Contains(body, `href="/invitations?page=2" data-pagination="next"`) {
		t.Errorf("next link should be /invitations?page=2")
	}
	if strings.Contains(body, "/revoke?") {
		t.Errorf("pagination must not link to a POST-only route")
	}
}

func TestInvitationsRevokeRedirectsToList(t *testing.T) {
	rec := do(invitationsRouter(25), http.MethodPost, "/invitations/inv01/revoke", url.Values{})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/invitations" {
		t.Errorf("revoke = %d -> %q, want 303 /invitations", rec.Code, rec.Header().Get("Location"))
	}
}
