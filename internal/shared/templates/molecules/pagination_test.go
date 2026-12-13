package molecules

import (
	"net/url"
	"strings"
	"testing"

	"github.com/leoarkiteto/zelo/internal/shared/i18n"
	"github.com/leoarkiteto/zelo/internal/shared/pagination"
	"github.com/leoarkiteto/zelo/internal/shared/templates/testutil"
)

func renderPagination(t *testing.T, l i18n.Language, page, total int, q url.Values) string {
	t.Helper()
	p := pagination.New(page, total)
	return testutil.RenderToString(t, Pagination(PaginationFrom(l, p, "/finance", q, "page")))
}

func TestPaginationHiddenForSinglePage(t *testing.T) {
	for _, total := range []int{0, 1, 20} {
		if html := renderPagination(t, i18n.LanguagePTBR, 1, total, nil); strings.Contains(html, "<nav") {
			t.Errorf("total %d: expected no nav, got %q", total, html)
		}
	}
}

// inOrder asserts every needle appears in html, in the given order.
func inOrder(t *testing.T, html string, needles ...string) {
	t.Helper()
	pos := 0
	for _, n := range needles {
		i := strings.Index(html[pos:], n)
		if i < 0 {
			t.Errorf("missing or out of order %q in %q", n, html)
			return
		}
		pos += i + len(n)
	}
}

func TestPaginationMiddlePageOrderAndItems(t *testing.T) {
	q := url.Values{"status": {"open"}, "flash": {"x"}}
	html := renderPagination(t, i18n.LanguagePTBR, 2, 25*pagination.PageSize, q)
	inOrder(t, html,
		`data-pagination="first"`, `data-pagination="prev"`,
		`aria-label="Página 1"`, `aria-current="page">2<`, `aria-label="Página 3"`, `aria-label="Página 4"`,
		`class="page-gap"`, `aria-label="Página 25"`,
		`data-pagination="next"`, `data-pagination="last"`)
	if strings.Count(html, `class="page-gap"`) != 1 || !strings.Contains(html, `class="page-gap" aria-hidden="true"`) {
		t.Errorf("expected exactly one hidden ellipsis: %q", html)
	}
	if !strings.Contains(html, `class="page-link-current" aria-current="page">2<`) {
		t.Errorf("current page markup: %q", html)
	}
	if got := strings.Count(html, `aria-current="page"`); got != 1 {
		t.Errorf("want exactly one aria-current, got %d: %q", got, html)
	}
	if strings.Contains(html, `aria-label="Página 2"`) {
		t.Errorf("current page must not be a link: %q", html)
	}
	for _, want := range []string{
		`href="/finance?page=1&amp;status=open"`, `href="/finance?page=3&amp;status=open"`, `href="/finance?page=25&amp;status=open"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing href %q in %q", want, html)
		}
	}
	if strings.Contains(html, "flash") || strings.Contains(html, "page-link-disabled") {
		t.Errorf("unexpected flash or disabled control: %q", html)
	}
	if strings.Contains(html, "Página 2 de 25</") || !strings.Contains(html, `aria-label="Paginação, Página 2 de 25"`) {
		t.Errorf("position must only be in the nav aria-label: %q", html)
	}
	if !strings.Contains(html, `<nav class="flex flex-wrap items-center justify-center gap-2 py-4"`) {
		t.Errorf("row classes (centred, wrapping, padded away from the list): %q", html)
	}
	if !strings.Contains(html, `<span class="hidden sm:inline">Primeira</span>`) || !strings.Contains(html, ">first_page<") || !strings.Contains(html, ">chevron_left<") || !strings.Contains(html, ">chevron_right<") || !strings.Contains(html, ">last_page<") {
		t.Errorf("edge labels and icons: %q", html)
	}
}

func TestPaginationFirstPageDisablesFirstAndBack(t *testing.T) {
	html := renderPagination(t, i18n.LanguagePTBR, 1, 3*pagination.PageSize, nil)
	if got := strings.Count(html, `class="page-link-disabled" role="link" aria-disabled="true" aria-label="`); got != 2 {
		t.Errorf("want 2 disabled controls, got %d: %q", got, html)
	}
	if got := strings.Count(html, `aria-current="page"`); got != 1 || !strings.Contains(html, `class="page-link-current" aria-current="page">1<`) {
		t.Errorf("want exactly one aria-current on page 1, got %d: %q", got, html)
	}
	if strings.Contains(html, `data-pagination="first"`) || strings.Contains(html, `data-pagination="prev"`) {
		t.Errorf("first/prev must not be links: %q", html)
	}
	if !strings.Contains(html, `data-pagination="next"`) || !strings.Contains(html, `data-pagination="last"`) {
		t.Errorf("next/last must be links: %q", html)
	}
}

func TestPaginationLastPageDisablesNextAndLast(t *testing.T) {
	html := renderPagination(t, i18n.LanguagePTBR, 3, 3*pagination.PageSize, nil)
	if got := strings.Count(html, `class="page-link-disabled" role="link" aria-disabled="true" aria-label="`); got != 2 {
		t.Errorf("want 2 disabled controls, got %d: %q", got, html)
	}
	if got := strings.Count(html, `aria-current="page"`); got != 1 || !strings.Contains(html, `class="page-link-current" aria-current="page">3<`) {
		t.Errorf("want exactly one aria-current on page 3, got %d: %q", got, html)
	}
	if strings.Contains(html, `data-pagination="next"`) || strings.Contains(html, `data-pagination="last"`) {
		t.Errorf("next/last must not be links: %q", html)
	}
	if !strings.Contains(html, `data-pagination="first"`) || !strings.Contains(html, `data-pagination="prev"`) {
		t.Errorf("first/prev must be links: %q", html)
	}
}

func TestPaginationLocales(t *testing.T) {
	cases := map[i18n.Language][]string{
		i18n.LanguageEN: {">First<", ">Back<", ">Next<", ">Last<", `aria-label="Page 3"`, `aria-label="Pagination, Page 2 of 3"`,
			`data-pagination="first" aria-label="First"`, `data-pagination="prev" aria-label="Back"`,
			`data-pagination="next" aria-label="Next"`, `data-pagination="last" aria-label="Last"`},
		i18n.LanguagePTBR: {">Primeira<", ">Anterior<", ">Próxima<", ">Última<", `aria-label="Página 3"`, `aria-label="Paginação, Página 2 de 3"`,
			`data-pagination="first" aria-label="Primeira"`, `data-pagination="prev" aria-label="Anterior"`,
			`data-pagination="next" aria-label="Próxima"`, `data-pagination="last" aria-label="Última"`},
		i18n.LanguagePTPT: {">Primeira<", ">Anterior<", ">Seguinte<", ">Última<", `aria-label="Página 3"`, `aria-label="Paginação, Página 2 de 3"`,
			`data-pagination="first" aria-label="Primeira"`, `data-pagination="prev" aria-label="Anterior"`,
			`data-pagination="next" aria-label="Seguinte"`, `data-pagination="last" aria-label="Última"`},
	}
	for l, wants := range cases {
		html := renderPagination(t, l, 2, 3*pagination.PageSize, nil)
		for _, w := range wants {
			if !strings.Contains(html, w) {
				t.Errorf("%s missing %q in %q", l, w, html)
			}
		}
	}
}

func TestPaginationEscapesQueryValues(t *testing.T) {
	q := url.Values{"q": {`"><script>alert(1)</script>`}}
	html := renderPagination(t, i18n.LanguageEN, 2, 5*pagination.PageSize, q)
	if strings.Contains(html, "<script>") || strings.Contains(html, `"><`+"script") {
		t.Errorf("unescaped query value: %q", html)
	}
	if !strings.Contains(html, `data-pagination="next"`) {
		t.Errorf("expected next link: %q", html)
	}
}
