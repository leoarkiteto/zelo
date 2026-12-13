package handlers

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/leoarkiteto/zelo/internal/features/directory/domain"
	"github.com/leoarkiteto/zelo/internal/features/directory/services"
	"github.com/leoarkiteto/zelo/internal/shared/middleware"
	"github.com/leoarkiteto/zelo/internal/shared/model"
)

type fakeRoles struct{ roles []model.Role }

func (f *fakeRoles) ActiveRolesForUser(_ context.Context, _, _ string) ([]model.Role, error) {
	return f.roles, nil
}

type fakeAudit struct{}

func (fakeAudit) RecordEvent(context.Context, *string, model.AuditEventType, map[string]any) error {
	return nil
}

type fakeSessionReader struct{ sess model.Session }

func (f fakeSessionReader) Read(*http.Request) (model.Session, error) { return f.sess, nil }

type fakeUserLoader struct{ u model.User }

func (f fakeUserLoader) GetUserByID(_ context.Context, _ string) (model.User, error) {
	return f.u, nil
}

// fakeCategoryReader serves a fixed category list.
type fakeCategoryReader struct{ categories []domain.ServiceCategory }

func (f *fakeCategoryReader) ListActiveCategories(
	context.Context,
	string,
) ([]domain.ServiceCategory, error) {
	return f.categories, nil
}

func (f *fakeCategoryReader) ListCategories(
	context.Context,
	string,
) ([]domain.ServiceCategory, error) {
	return f.categories, nil
}

// fakeCategoryService fails every rename with renameErr.
type fakeCategoryService struct{ renameErr error }

func (f *fakeCategoryService) CreateCategory(context.Context, string, string, string) (string, error) {
	return "", nil
}

func (f *fakeCategoryService) RenameCategory(context.Context, string, string, string, string) error {
	return f.renameErr
}

func (f *fakeCategoryService) DeactivateCategory(context.Context, string, string, string) error {
	return nil
}

func syndicRouter(deps Deps) http.Handler {
	deps.Roles = &fakeRoles{roles: []model.Role{model.RoleSyndic}}
	deps.Audit = fakeAudit{}
	user := model.User{ID: "u1", Email: "syndic@example.com", Status: model.UserStatusActive}
	sess := model.Session{TokenHash: "th", UserID: "u1", CondominiumID: "c1", CSRFToken: "x"}
	mux := http.NewServeMux()
	RegisterRoutes(mux, deps)
	var root http.Handler = mux
	root = middleware.WithLocale(root)
	root = middleware.WithUser(fakeSessionReader{sess: sess}, fakeUserLoader{u: user})(root)
	return root
}

func TestCategoriesRenameErrorRerenderLinksToListPath(t *testing.T) {
	cats := make([]domain.ServiceCategory, 0, 25)
	for i := 0; i < 25; i++ {
		cats = append(cats, domain.ServiceCategory{
			ID: fmt.Sprintf("cat-%02d", i), CondominiumID: "c1",
			Name: fmt.Sprintf("Category %02d", i), Active: true,
		})
	}
	router := syndicRouter(Deps{
		Categories:          &fakeCategoryReader{categories: cats},
		DirectoryCategories: &fakeCategoryService{renameErr: services.ErrInvalidListing},
	})

	form := url.Values{"name": {""}}
	req := httptest.NewRequest(
		http.MethodPost, categoriesPath+"/cat-00/rename", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("rename POST = %d, want 400 re-render", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `href="`+categoriesPath+`?page=2" data-pagination="next"`) {
		t.Fatalf("Next link should be %q?page=2; body:\n%s", categoriesPath, body)
	}
	if strings.Contains(body, "/rename?page=") {
		t.Fatalf("pagination link leaked the POST path")
	}
}
