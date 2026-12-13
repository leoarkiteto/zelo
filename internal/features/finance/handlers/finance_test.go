package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/leoarkiteto/zelo/internal/features/finance/domain"
	"github.com/leoarkiteto/zelo/internal/features/finance/services"
	"github.com/leoarkiteto/zelo/internal/shared/middleware"
	"github.com/leoarkiteto/zelo/internal/shared/model"
	"github.com/leoarkiteto/zelo/internal/shared/pagination"
)

type fakeRoles struct{ roles []model.Role }

func (f *fakeRoles) ActiveRolesForUser(_ context.Context, _, _ string) ([]model.Role, error) {
	return f.roles, nil
}

type fakeSessionReader struct{ sess model.Session }

func (f fakeSessionReader) Read(*http.Request) (model.Session, error) { return f.sess, nil }

type fakeUserLoader struct{ u model.User }

func (f fakeUserLoader) GetUserByID(_ context.Context, _ string) (model.User, error) { return f.u, nil }

type fakeAccountReader struct {
	account domain.FinancialAccount
	err     error
}

func (f *fakeAccountReader) GetByID(_ context.Context, _ string) (domain.FinancialAccount, error) {
	return f.account, f.err
}

type fakeUnitLister struct{ units []model.Unit }

func (f *fakeUnitLister) ListUnitsForCondominium(context.Context, string) ([]model.Unit, error) {
	return f.units, nil
}

type fakeFinance struct {
	createErr         error
	editErr           error
	settleErr         error
	cancelErr         error
	list              []domain.FinancialAccount
	sum               services.MonthSummary
	quotaIDs          map[string]bool
	lateFees          map[string]domain.QuotaPeriod
	overview          services.Overview
	overviewErr       error
	lastPeriod        domain.Period
	lastOverviewCondo string
	created           bool
	lastCreate        services.AccountInput
	lastSettle        string
	lastCancel        string
	lastEdit          string
	lastFilter        services.AccountFilter
	lastPage          int
}

func (f *fakeFinance) CreateAccount(_ context.Context, _, _ string, in services.AccountInput) (domain.FinancialAccount, error) {
	f.created = true
	f.lastCreate = in
	if f.createErr != nil {
		return domain.FinancialAccount{}, f.createErr
	}
	return domain.FinancialAccount{ID: "a1", Title: in.Title, AmountCents: 35000, Status: domain.StatusPending}, nil
}

func (f *fakeFinance) EditAccount(_ context.Context, _, id, _ string, in services.AccountInput) error {
	f.lastEdit = id
	return f.editErr
}

func (f *fakeFinance) SettleAccount(_ context.Context, _, id, _, date string) error {
	f.lastSettle = id
	return f.settleErr
}

func (f *fakeFinance) CancelAccount(_ context.Context, _, id, _ string) error {
	f.lastCancel = id
	if f.quotaIDs[id] {
		return services.ErrQuotaManaged
	}
	return f.cancelErr
}

func (f *fakeFinance) ListAccountsPageWithFlags(_ context.Context, _ string, filter services.AccountFilter, requested int) ([]services.AccountRow, pagination.Page, error) {
	f.lastFilter = filter
	f.lastPage = requested
	items, page := pagination.Slice(f.list, requested)
	rows := make([]services.AccountRow, len(items))
	for i, a := range items {
		rows[i] = services.AccountRow{Account: a, IsQuota: f.quotaIDs[a.ID]}
		if origin, ok := f.lateFees[a.ID]; ok {
			rows[i].IsLateFee, rows[i].LateFeeOrigin = true, domain.LateFeeOrigin{Origin: origin}
		}
		if rows[i].IsQuota {
			rows[i].Period = domain.QuotaPeriod{Year: 2026, Periodicity: domain.PeriodicityQuarterly, Index: 2, UnitCode: "A"}
		}
	}
	return rows, page, nil
}

func (f *fakeFinance) IsQuotaAccount(_ context.Context, id string) (bool, error) {
	return f.quotaIDs[id], nil
}

func (f *fakeFinance) QuotaPeriod(_ context.Context, id string) (domain.QuotaPeriod, bool, error) {
	if !f.quotaIDs[id] {
		return domain.QuotaPeriod{}, false, nil
	}
	return domain.QuotaPeriod{Year: 2026, Periodicity: domain.PeriodicityQuarterly, Index: 2, UnitCode: "A"}, true, nil
}

func (f *fakeFinance) IsLateFeeAccount(_ context.Context, id string) (bool, error) {
	_, ok := f.lateFees[id]
	return ok, nil
}

func (f *fakeFinance) LateFeeOrigin(_ context.Context, id string) (domain.LateFeeOrigin, bool, error) {
	origin, ok := f.lateFees[id]
	return domain.LateFeeOrigin{Origin: origin}, ok, nil
}

func (f *fakeFinance) Summary(context.Context, string, time.Time) (services.MonthSummary, error) {
	return f.sum, nil
}

func (f *fakeFinance) Overview(_ context.Context, condominiumID string, p domain.Period) (services.Overview, error) {
	f.lastPeriod = p
	f.lastOverviewCondo = condominiumID
	if f.overviewErr != nil {
		return services.Overview{}, f.overviewErr
	}
	o := f.overview
	o.Period = p
	return o, nil
}

func (f *fakeFinance) ResolvePeriod(raw string) domain.Period {
	return domain.ParsePeriod(raw, time.Now())
}

type countingRoles struct {
	roles []model.Role
	calls int
}

func (f *countingRoles) ActiveRolesForUser(_ context.Context, _, _ string) ([]model.Role, error) {
	f.calls++
	return f.roles, nil
}

type fakeAudit struct{ events []model.AuditEventType }

func (f *fakeAudit) RecordEvent(_ context.Context, _ *string, t model.AuditEventType, _ map[string]any) error {
	f.events = append(f.events, t)
	return nil
}

func financeRouter(user *model.User, sess *model.Session, deps Deps) http.Handler {
	mux := http.NewServeMux()
	RegisterRoutes(mux, deps)
	var root http.Handler = mux
	if user != nil && sess != nil {
		root = middleware.WithLocale(root)
		root = middleware.WithUser(fakeSessionReader{sess: *sess}, fakeUserLoader{u: *user})(root)
	}
	return root
}

func syndicSession() (*model.User, *model.Session) {
	user := &model.User{ID: "u1", Email: "syndic@example.com", Status: model.UserStatusActive}
	sess := &model.Session{TokenHash: "th", UserID: "u1", CondominiumID: "c1", CSRFToken: "x"}
	return user, sess
}

func baseDeps(fin *fakeFinance) Deps {
	return Deps{
		Roles:   &fakeRoles{roles: []model.Role{model.RoleSyndic}},
		Units:   &fakeUnitLister{},
		Finance: fin,
	}
}

func TestFinanceUnauthenticatedRedirects(t *testing.T) {
	router := financeRouter(nil, nil, baseDeps(&fakeFinance{}))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance", nil))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
		t.Fatalf("GET /finance = %d %q, want 303 /login", rec.Code, rec.Header().Get("Location"))
	}
}

func TestFinanceIsSyndicOnly(t *testing.T) {
	user := &model.User{ID: "u1", Email: "owner@example.com", Status: model.UserStatusActive}
	sess := &model.Session{TokenHash: "th", UserID: "u1", CondominiumID: "c1", CSRFToken: "x"}
	deps := baseDeps(&fakeFinance{})
	deps.Roles = &fakeRoles{roles: []model.Role{model.RoleOwner}}
	router := financeRouter(user, sess, deps)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("owner on /finance = %d, want 403", rec.Code)
	}
}

func TestFinanceDashboardRenders(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{
		list: []domain.FinancialAccount{{
			ID: "a1", CondominiumID: "c1", Type: domain.AccountTypePayable,
			Title: "Manutenção do portão", Category: domain.CategoryMaintenance,
			AmountCents: 35000, DueDate: time.Now().Add(7 * 24 * time.Hour), Status: domain.StatusPending,
		}},
		sum: services.MonthSummary{TotalReceivableCents: 50000, TotalPayableCents: 35000, ProjectedBalanceCents: 15000},
	}
	router := financeRouter(user, sess, baseDeps(fin))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /finance = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Manutenção do portão", "R$ 350.00", "Pending", "Maintenance"} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard is missing %q", want)
		}
	}
	if !strings.Contains(body, "Accounts payable &amp; receivable") {
		t.Errorf("dashboard is missing the page title")
	}
}

func TestFinanceNewFormRenders(t *testing.T) {
	user, sess := syndicSession()
	router := financeRouter(user, sess, baseDeps(&fakeFinance{}))

	for _, tt := range []struct{ query, want string }{
		{"type=payable", "Register an expense"},
		{"type=receivable", "Register revenue"},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance/new?"+tt.query, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /finance/new?%s = %d, want 200", tt.query, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tt.want) {
			t.Errorf("form for %q missing %q", tt.query, tt.want)
		}
	}
}

func TestFinanceCreatePOST(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{}
	router := financeRouter(user, sess, baseDeps(fin))

	form := url.Values{
		"type": {"payable"}, "title": {"Manutenção do portão"},
		"category": {"maintenance"}, "amount": {"350.00"}, "due_date": {"2026-08-30"},
		"status": {"pending"}, "csrf_token": {"x"},
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/finance", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/finance?flash=created" {
		t.Fatalf("POST /finance = %d %q, want 303 /finance?flash=created", rec.Code, rec.Header().Get("Location"))
	}
	if !fin.created || fin.lastCreate.Title != "Manutenção do portão" {
		t.Fatalf("service not called correctly: %+v", fin.lastCreate)
	}
}

func TestFinanceCreateValidationErrorRerenders(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{createErr: services.ErrInvalidAmount}
	router := financeRouter(user, sess, baseDeps(fin))

	form := url.Values{
		"type": {"payable"}, "title": {"Manutenção do portão"},
		"category": {"maintenance"}, "amount": {"0"}, "due_date": {"2026-08-30"},
		"status": {"pending"}, "csrf_token": {"x"},
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/finance", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /finance invalid = %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Enter a valid amount") {
		t.Errorf("validation error not shown: %s", rec.Body.String())
	}
}

func TestFinanceSettleRequiresDate(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{settleErr: services.ErrSettlementDateRequired}
	deps := baseDeps(fin)
	deps.Accounts = &fakeAccountReader{account: domain.FinancialAccount{
		ID: "a1", CondominiumID: "c1", Status: domain.StatusPending,
	}}
	router := financeRouter(user, sess, deps)

	form := url.Values{"settlement_date": {""}, "csrf_token": {"x"}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/finance/a1/settle", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("POST settle without date = %d, want 422 re-render", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "A transaction date is required") {
		t.Errorf("settle date error not shown")
	}
}

// settleQuotas records the quota settlement the handler routes to.
type settleQuotas struct {
	fakeQuotas
	err      error
	calls    int
	decision string
	on       time.Time
}

func (s *settleQuotas) SettleQuota(_ context.Context, _, _, _ string, on time.Time, decision string) error {
	s.calls++
	s.decision, s.on = decision, on
	return s.err
}

func settleQuotaRequest(t *testing.T, fin *fakeFinance, q *settleQuotas, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	user, sess := syndicSession()
	deps := baseDeps(fin)
	deps.Quotas = q
	deps.Accounts = &fakeAccountReader{account: domain.FinancialAccount{
		ID: "a1", CondominiumID: "c1", Status: domain.StatusPending, Type: domain.AccountTypeReceivable,
	}}
	router := financeRouter(user, sess, deps)
	form.Set("csrf_token", "x")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/finance/a1/settle", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(rec, req)
	return rec
}

func TestFinanceSettleRoutesQuotaChargesToSettleQuota(t *testing.T) {
	fin := &fakeFinance{quotaIDs: map[string]bool{"a1": true}}
	q := &settleQuotas{}
	rec := settleQuotaRequest(t, fin, q, url.Values{"settlement_date": {"2026-03-15"}, "late_fee_decision": {"waive"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/finance?flash=settled" {
		t.Fatalf("POST settle = %d %q, want 303 settled", rec.Code, rec.Header().Get("Location"))
	}
	if q.calls != 1 || q.decision != "waive" || !q.on.Equal(time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("SettleQuota got calls=%d decision=%q on=%v", q.calls, q.decision, q.on)
	}
	if fin.lastSettle != "" {
		t.Fatal("a quota charge must not use the generic settle")
	}
}

func TestFinanceSettleQuotaDecisionRequiredRendersError(t *testing.T) {
	fin := &fakeFinance{quotaIDs: map[string]bool{"a1": true}}
	q := &settleQuotas{err: services.ErrLateFeeDecisionRequired}
	rec := settleQuotaRequest(t, fin, q, url.Values{"settlement_date": {"2026-03-15"}})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("POST settle = %d, want 422 re-render of the settle page", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Choose whether to apply or waive the late fee") {
		t.Errorf("decision-required error not shown: %s", rec.Body.String())
	}
	if q.decision != "" {
		t.Fatalf("decision = %q, want the empty form value", q.decision)
	}
}

func TestFinanceSettleNonQuotaKeepsGenericPath(t *testing.T) {
	fin := &fakeFinance{}
	q := &settleQuotas{}
	rec := settleQuotaRequest(t, fin, q, url.Values{"settlement_date": {"2026-03-15"}})
	if rec.Code != http.StatusSeeOther || fin.lastSettle != "a1" || q.calls != 0 {
		t.Fatalf("code=%d generic=%q quota calls=%d", rec.Code, fin.lastSettle, q.calls)
	}
}

func TestFinanceReceiptMissingReturns404(t *testing.T) {
	user, sess := syndicSession()
	deps := baseDeps(&fakeFinance{})
	deps.Accounts = &fakeAccountReader{account: domain.FinancialAccount{
		ID: "a1", CondominiumID: "c1", Status: domain.StatusSettled,
	}}
	router := financeRouter(user, sess, deps)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance/a1/receipt", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET receipt without file = %d, want 404", rec.Code)
	}
}

func TestHealthRedirectsToHome(t *testing.T) {
	user, sess := syndicSession()
	router := financeRouter(user, sess, baseDeps(&fakeFinance{}))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance/health", nil))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("GET /finance/health = %d %q, want 303 /", rec.Code, rec.Header().Get("Location"))
	}
}

func overviewReq(target string, hx bool) *http.Request {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if hx {
		req.Header.Set("HX-Request", "true")
	}
	return req
}

func overviewFinance() *fakeFinance {
	return &fakeFinance{overview: services.Overview{TotalInCents: 50000, TotalOutCents: 35000, BalanceCents: 15000}}
}

func TestOverviewFragmentVsFullPage(t *testing.T) {
	user, sess := syndicSession()
	deps := baseDeps(overviewFinance())
	deps.Roles = &fakeRoles{roles: []model.Role{model.RoleOwner}}
	router := financeRouter(user, sess, deps)

	frag := httptest.NewRecorder()
	router.ServeHTTP(frag, overviewReq("/finance/overview", true))
	if frag.Code != http.StatusOK {
		t.Fatalf("HX overview = %d, want 200", frag.Code)
	}
	if strings.Contains(frag.Body.String(), "<html") || !strings.Contains(frag.Body.String(), `id="finance-overview"`) {
		t.Errorf("HX response should be the bare panel")
	}
	if frag.Header().Get("Vary") != "HX-Request" {
		t.Errorf("Vary = %q, want HX-Request", frag.Header().Get("Vary"))
	}

	full := httptest.NewRecorder()
	router.ServeHTTP(full, overviewReq("/finance/overview", false))
	if full.Code != http.StatusOK {
		t.Fatalf("full overview = %d, want 200", full.Code)
	}
	if !strings.Contains(full.Body.String(), "<html") || !strings.Contains(full.Body.String(), `id="finance-overview"`) {
		t.Errorf("non-HX response should be the full page")
	}
	if full.Header().Get("Vary") != "HX-Request" {
		t.Errorf("Vary = %q, want HX-Request", full.Header().Get("Vary"))
	}
}

func TestOverviewNoRoleForbidden(t *testing.T) {
	user, sess := syndicSession()
	for _, hx := range []bool{true, false} {
		audit := &fakeAudit{}
		deps := baseDeps(overviewFinance())
		deps.Roles = &fakeRoles{}
		deps.Audit = audit
		router := financeRouter(user, sess, deps)

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, overviewReq("/finance/overview", hx))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("hx=%v: = %d, want 403", hx, rec.Code)
		}
		if hx && !strings.Contains(rec.Body.String(), "Financial panel unavailable") {
			t.Errorf("hx: expected no-access partial, got %q", rec.Body.String())
		}
		if len(audit.events) != 1 || audit.events[0] != model.AuditAccessDenied {
			t.Errorf("hx=%v: audit events = %v, want one access_denied", hx, audit.events)
		}
	}
}

func TestOverviewUnauthenticated(t *testing.T) {
	router := financeRouter(nil, nil, baseDeps(overviewFinance()))

	hx := httptest.NewRecorder()
	router.ServeHTTP(hx, overviewReq("/finance/overview", true))
	if hx.Header().Get("HX-Redirect") != "/login" || hx.Code/100 == 3 {
		t.Fatalf("HX unauth = %d HX-Redirect=%q, want non-3xx with /login", hx.Code, hx.Header().Get("HX-Redirect"))
	}

	plain := httptest.NewRecorder()
	router.ServeHTTP(plain, overviewReq("/finance/overview", false))
	if plain.Code != http.StatusSeeOther || plain.Header().Get("Location") != "/login" {
		t.Fatalf("plain unauth = %d %q, want 303 /login", plain.Code, plain.Header().Get("Location"))
	}
}

func TestOverviewInvalidPeriodFallsBack(t *testing.T) {
	user, sess := syndicSession()
	fin := overviewFinance()
	router := financeRouter(user, sess, baseDeps(fin))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, overviewReq("/finance/overview?period=garbage", true))
	if rec.Code != http.StatusOK {
		t.Fatalf("= %d, want 200", rec.Code)
	}
	if want := domain.ParsePeriod("", time.Now()); fin.lastPeriod.Param() != want.Param() {
		t.Errorf("period = %q, want default %q", fin.lastPeriod.Param(), want.Param())
	}
	if fin.lastOverviewCondo != "c1" {
		t.Errorf("condominium = %q, want session c1", fin.lastOverviewCondo)
	}
}

func TestOverviewSyndicOnlyElements(t *testing.T) {
	user, sess := syndicSession()
	for _, tt := range []struct {
		role model.Role
		want bool
	}{{model.RoleSyndic, true}, {model.RoleTenant, false}} {
		deps := baseDeps(overviewFinance())
		deps.Roles = &fakeRoles{roles: []model.Role{tt.role}}
		rec := httptest.NewRecorder()
		financeRouter(user, sess, deps).ServeHTTP(rec, overviewReq("/finance/overview", true))
		if got := strings.Contains(rec.Body.String(), "Manage finances"); got != tt.want {
			t.Errorf("role %s: manage link present = %v, want %v", tt.role, got, tt.want)
		}
	}
}

func TestOverviewSingleRoleLookup(t *testing.T) {
	user, sess := syndicSession()
	for _, tt := range []struct {
		role model.Role
		want bool
	}{{model.RoleSyndic, true}, {model.RoleTenant, false}} {
		for _, hx := range []bool{true, false} {
			roles := &countingRoles{roles: []model.Role{tt.role}}
			deps := baseDeps(overviewFinance())
			deps.Roles = roles
			rec := httptest.NewRecorder()
			financeRouter(user, sess, deps).ServeHTTP(rec, overviewReq("/finance/overview", hx))
			if rec.Code != http.StatusOK {
				t.Fatalf("role %s hx=%v: = %d, want 200", tt.role, hx, rec.Code)
			}
			if roles.calls != 1 {
				t.Errorf("role %s hx=%v: ActiveRolesForUser calls = %d, want 1", tt.role, hx, roles.calls)
			}
			if got := strings.Contains(rec.Body.String(), "Manage finances"); got != tt.want {
				t.Errorf("role %s hx=%v: manage link present = %v, want %v", tt.role, hx, got, tt.want)
			}
		}
	}
}

func TestOverviewServiceError(t *testing.T) {
	user, sess := syndicSession()
	fin := overviewFinance()
	fin.overviewErr = errors.New("boom")
	router := financeRouter(user, sess, baseDeps(fin))

	hx := httptest.NewRecorder()
	router.ServeHTTP(hx, overviewReq("/finance/overview", true))
	if hx.Code != http.StatusInternalServerError || !strings.Contains(hx.Body.String(), "Try again") ||
		!strings.Contains(hx.Body.String(), `id="finance-overview"`) {
		t.Fatalf("HX error = %d %q, want 500 error partial", hx.Code, hx.Body.String())
	}

	plain := httptest.NewRecorder()
	router.ServeHTTP(plain, overviewReq("/finance/overview", false))
	if plain.Code != http.StatusInternalServerError || !strings.Contains(plain.Body.String(), "<html") {
		t.Fatalf("plain error = %d, want 500 shared error page", plain.Code)
	}
}

func TestFinanceInadimplentesFilter(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{}
	router := financeRouter(user, sess, baseDeps(fin))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance?status=inadimplentes", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /finance?status=inadimplentes = %d, want 200", rec.Code)
	}
	if fin.lastFilter.Type != domain.AccountTypeReceivable || fin.lastFilter.Status != domain.StatusOverdue {
		t.Fatalf("inadimplentes filter = %+v, want receivable+overdue", fin.lastFilter)
	}
	if !strings.Contains(rec.Body.String(), `value="inadimplentes" selected`) {
		t.Errorf("inadimplentes option is not shown as selected")
	}
}

func manyAccounts(n int) []domain.FinancialAccount {
	out := make([]domain.FinancialAccount, n)
	for i := range out {
		out[i] = domain.FinancialAccount{
			ID: fmt.Sprintf("a%02d", i), Type: domain.AccountTypePayable, Title: fmt.Sprintf("Conta %02d", i),
			Category: domain.Category("water"), Status: domain.StatusPending, DueDate: time.Now(),
		}
	}
	return out
}

func TestFinancePagination(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{list: manyAccounts(45), sum: services.MonthSummary{TotalPayableCents: 12345}}
	router := financeRouter(user, sess, baseDeps(fin))
	get := func(target string) (int, string) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		return rec.Code, rec.Body.String()
	}

	code, body1 := get("/finance")
	if code != http.StatusOK || strings.Count(body1, "/settle") != 20 {
		t.Fatalf("page 1: code=%d settle links=%d, want 200 and 20", code, strings.Count(body1, "/settle"))
	}
	if !strings.Contains(body1, `aria-label="Pagination, Page 1 of 3"`) {
		t.Errorf("page 1 nav missing aria-label 'Pagination, Page 1 of 3'")
	}
	code, body3 := get("/finance?page=3")
	if code != http.StatusOK || strings.Count(body3, "/settle") != 5 {
		t.Fatalf("page 3: code=%d settle links=%d, want 200 and 5", code, strings.Count(body3, "/settle"))
	}
	for _, raw := range []string{"abc", "0", "-3"} {
		if code, body := get("/finance?page=" + raw); code != http.StatusOK || strings.Count(body, "/settle") != 20 {
			t.Errorf("page=%s: code=%d rows=%d, want page 1", raw, code, strings.Count(body, "/settle"))
		}
	}
	if code, body := get("/finance?page=999"); code != http.StatusOK || strings.Count(body, "/settle") != 5 {
		t.Errorf("page=999: code=%d rows=%d, want last page", code, strings.Count(body, "/settle"))
	}

	// Summary unchanged across pages (AC-7): same figure rendered on page 1 and 3.
	if !strings.Contains(body1, "123.45") || !strings.Contains(body3, "123.45") {
		t.Errorf("summary card differs across pages")
	}

	// Links keep filters and drop flash (AC-4).
	_, body := get("/finance?type=payable&status=pending&q=agua&flash=created&page=1")
	if fin.lastFilter.Query != "agua" || fin.lastPage != 1 {
		t.Fatalf("filter/page not parsed: %+v page=%d", fin.lastFilter, fin.lastPage)
	}
	nextEnd := strings.Index(body, `" data-pagination="next"`)
	if nextEnd < 0 {
		t.Fatalf("next link missing")
	}
	nextStart := strings.LastIndex(body[:nextEnd], `href="`)
	nextHref := ""
	if nextStart >= 0 {
		nextHref = body[nextStart:nextEnd]
	}
	if !strings.Contains(nextHref, "page=2") {
		t.Fatalf("next edge link = %q, want page=2", nextHref)
	}
	for _, want := range []string{"type=payable", "status=pending", "q=agua"} {
		if !strings.Contains(body, want) {
			t.Errorf("pagination links lack %q", want)
		}
	}
	if strings.Contains(nextHref, "flash") {
		t.Errorf("next link keeps flash: %s", nextHref)
	}
}

// accountMultipart builds a multipart POST /finance request with the given
// receipt part (contentType "" means no receipt part).
func accountMultipart(t *testing.T, contentType string, content []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	writeField := func(k, v string) {
		if err := w.WriteField(k, v); err != nil {
			t.Fatalf("write field %s: %v", k, err)
		}
	}
	writeField("type", "payable")
	writeField("title", "Manutenção do portão")
	writeField("category", "maintenance")
	writeField("amount", "350.00")
	writeField("due_date", "2026-08-30")
	writeField("status", "pending")
	writeField("csrf_token", "x")
	if contentType != "" {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", `form-data; name="receipt"; filename="recibo"`)
		h.Set("Content-Type", contentType)
		part, err := w.CreatePart(h)
		if err != nil {
			t.Fatalf("create part: %v", err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatalf("write part: %v", err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/finance", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

var pngBytes = append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, []byte("filler data")...)

func TestFinanceCreatePOSTWithReceipt(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{}
	deps := baseDeps(fin)
	deps.UploadDir = t.TempDir()
	router := financeRouter(user, sess, deps)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, accountMultipart(t, "image/png", pngBytes))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /finance with receipt = %d, want 303", rec.Code)
	}
	if fin.lastCreate.ReceiptPath == "" || !strings.HasSuffix(fin.lastCreate.ReceiptPath, ".png") {
		t.Fatalf("receipt not stored: %+v", fin.lastCreate)
	}
	entries, err := os.ReadDir(deps.UploadDir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected 1 stored receipt, got %v (%v)", entries, err)
	}
}

func TestFinanceCreatePOSTRejectsSpoofedReceipt(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{}
	deps := baseDeps(fin)
	deps.UploadDir = t.TempDir()
	router := financeRouter(user, sess, deps)

	// Client claims image/png but the content sniffs as text/plain (T057).
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, accountMultipart(t, "image/png", []byte("this is definitely not an image")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("spoofed receipt = %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Receipt must be a PDF") {
		t.Errorf("receipt error not shown")
	}
	if entries, _ := os.ReadDir(deps.UploadDir); len(entries) != 0 {
		t.Fatalf("spoofed receipt must not be stored, found %d files", len(entries))
	}
}

func TestFinanceCreatePOSTRejectsOversizeReceipt(t *testing.T) {
	user, sess := syndicSession()
	fin := &fakeFinance{}
	deps := baseDeps(fin)
	deps.UploadDir = t.TempDir()
	router := financeRouter(user, sess, deps)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, accountMultipart(t, "image/png", make([]byte, 5<<20+1)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("oversize receipt = %d, want 400", rec.Code)
	}
}

func TestFinanceReceiptDownloadSyndic(t *testing.T) {
	user, sess := syndicSession()
	dir := t.TempDir()
	payload := []byte("%PDF-1.4 fake pdf body")
	if err := os.WriteFile(filepath.Join(dir, "abc.pdf"), payload, 0o644); err != nil {
		t.Fatalf("write receipt: %v", err)
	}
	deps := baseDeps(&fakeFinance{})
	deps.UploadDir = dir
	deps.Accounts = &fakeAccountReader{account: domain.FinancialAccount{
		ID: "a1", CondominiumID: "c1", Status: domain.StatusSettled,
		ReceiptPath: "abc.pdf", ReceiptName: "recibo.pdf",
	}}
	router := financeRouter(user, sess, deps)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance/a1/receipt", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET receipt = %d, want 200", rec.Code)
	}
	if !bytes.Equal(rec.Body.Bytes(), payload) {
		t.Errorf("receipt body mismatch")
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "recibo.pdf") {
		t.Errorf("Content-Disposition = %q, want attachment with recibo.pdf", cd)
	}
}

func TestFinanceReceiptDownloadResidentForbidden(t *testing.T) {
	user := &model.User{ID: "u2", Email: "owner@example.com", Status: model.UserStatusActive}
	sess := &model.Session{TokenHash: "th", UserID: "u2", CondominiumID: "c1", CSRFToken: "x"}
	deps := baseDeps(&fakeFinance{})
	deps.Roles = &fakeRoles{roles: []model.Role{model.RoleOwner}}
	router := financeRouter(user, sess, deps)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/finance/a1/receipt", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("resident on receipt = %d, want 403", rec.Code)
	}
}
