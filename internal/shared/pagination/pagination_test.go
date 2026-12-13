package pagination

import (
	"math"
	"net/url"
	"testing"
)

func TestParse(t *testing.T) {
	cases := map[string]int{
		"": 1, "abc": 1, "0": 1, "-3": 1, "1": 1, "7": 7, "2.5": 1, "+": 1, "-": 1,
		"+3": 3,
		// Overflowing input makes strconv.Atoi return a range error, which
		// resolves to page 1 (not a huge page clamped later).
		"99999999999999999999": 1, "99999999999999999999999": 1,
	}
	for in, want := range cases {
		if got := Parse(in); got != want {
			t.Errorf("Parse(%q)=%d want %d", in, got, want)
		}
	}
}

func TestNew(t *testing.T) {
	cases := []struct {
		req, total, num, pages int
	}{
		{1, 0, 1, 1}, {5, 0, 1, 1}, {0, 10, 1, 1}, {-2, 10, 1, 1},
		{1, 20, 1, 1}, {2, 20, 1, 1}, {1, 21, 1, 2}, {2, 21, 2, 2},
		{9, 21, 2, 2}, {3, 100, 3, 5}, {1, -5, 1, 1},
	}
	for _, c := range cases {
		p := New(c.req, c.total)
		if p.Number != c.num || p.TotalPages != c.pages || p.Size != PageSize {
			t.Errorf("New(%d,%d)=%+v want num %d pages %d", c.req, c.total, p, c.num, c.pages)
		}
	}
	if New(1, -5).Total != 0 {
		t.Error("negative total should be 0")
	}
}

func TestNewSized(t *testing.T) {
	cases := []struct {
		req, total, size, num, pages, wantSize int
	}{
		{1, 0, 10, 1, 1, 10}, {2, 25, 10, 2, 3, 10}, {9, 25, 10, 3, 3, 10},
		{0, 25, 10, 1, 3, 10}, {2, 45, 0, 2, 3, PageSize}, {1, 45, -4, 1, 3, PageSize},
		{1, -5, 10, 1, 1, 10},
	}
	for _, c := range cases {
		p := NewSized(c.req, c.total, c.size)
		if p.Number != c.num || p.TotalPages != c.pages || p.Size != c.wantSize {
			t.Errorf("NewSized(%d,%d,%d)=%+v want num %d pages %d size %d",
				c.req, c.total, c.size, p, c.num, c.pages, c.wantSize)
		}
	}
	if New(3, 100) != NewSized(3, 100, PageSize) {
		t.Error("New should equal NewSized with PageSize")
	}
}

func TestOffsetPrevNext(t *testing.T) {
	p := New(2, 45)
	if p.Offset() != 20 || !p.HasPrev() || !p.HasNext() {
		t.Errorf("middle page: %+v", p)
	}
	p = New(1, 45)
	if p.Offset() != 0 || p.HasPrev() || !p.HasNext() {
		t.Errorf("first page: %+v", p)
	}
	p = New(3, 45)
	if p.Offset() != 40 || !p.HasPrev() || p.HasNext() {
		t.Errorf("last page: %+v", p)
	}
}

func TestSlice(t *testing.T) {
	mk := func(n int) []int {
		s := make([]int, n)
		for i := range s {
			s[i] = i
		}
		return s
	}
	cases := []struct {
		n, req, wantLen, wantPages, wantNum, first int
	}{
		{0, 1, 0, 1, 1, -1},
		{20, 1, 20, 1, 1, 0},
		{21, 1, 20, 2, 1, 0},
		{21, 2, 1, 2, 2, 20},
		{21, 99, 1, 2, 2, 20},
		{50, 3, 10, 3, 3, 40},
		{50, 0, 20, 3, 1, 0},
	}
	for _, c := range cases {
		got, p := Slice(mk(c.n), c.req)
		if len(got) != c.wantLen || p.TotalPages != c.wantPages || p.Number != c.wantNum {
			t.Errorf("Slice(n=%d,req=%d): len=%d page=%+v", c.n, c.req, len(got), p)
		}
		if c.wantLen > 0 && got[0] != c.first {
			t.Errorf("Slice(n=%d,req=%d): first=%d want %d", c.n, c.req, got[0], c.first)
		}
	}
}

func TestURL(t *testing.T) {
	q := url.Values{"status": {"open"}, "flash": {"saved"}, "page": {"2", "5"}, "a b": {"x&y"}}
	got := URL("/finance", q, "page", 3)
	want := "/finance?a+b=x%26y&page=3&status=open"
	if got != want {
		t.Errorf("URL=%q want %q", got, want)
	}
	if len(q["page"]) != 2 || q.Get("flash") != "saved" || len(q) != 4 {
		t.Errorf("q mutated: %v", q)
	}
	if got := URL("/x", nil, "p", 1); got != "/x?p=1" {
		t.Errorf("nil q: %q", got)
	}
	if got := URL("/x", nil, "p", 0); got != "/x?p=0" {
		t.Errorf("zero: %q", got)
	}
	if got := URL("/x", nil, "p", -7); got != "/x?p=-7" {
		t.Errorf("negative: %q", got)
	}
}

func TestWindow(t *testing.T) {
	const e = -1 // ellipsis marker
	cases := []struct {
		name             string
		cur, total, sibs int
		want             []int
	}{
		{"near start", 2, 25, 2, []int{1, 2, 3, 4, e, 25}},
		{"middle", 12, 25, 2, []int{1, e, 10, 11, 12, 13, 14, e, 25}},
		{"near end", 24, 25, 2, []int{1, e, 22, 23, 24, 25}},
		{"small no ellipsis", 3, 5, 2, []int{1, 2, 3, 4, 5}},
		{"single page", 1, 1, 2, []int{1}},
		{"single skipped page shown left", 5, 25, 2, []int{1, 2, 3, 4, 5, 6, 7, e, 25}},
		{"single skipped page shown right", 21, 25, 2, []int{1, e, 19, 20, 21, 22, 23, 24, 25}},
		{"two skipped pages get ellipsis", 6, 25, 2, []int{1, e, 4, 5, 6, 7, 8, e, 25}},
		{"current too high clamps", 99, 25, 2, []int{1, e, 23, 24, 25}},
		{"current too low clamps", -4, 25, 2, []int{1, 2, 3, e, 25}},
		{"total below one", 3, 0, 2, []int{1}},
		{"negative total", 1, -7, 2, []int{1}},
		{"negative siblings is zero", 12, 25, -3, []int{1, e, 12, e, 25}},
		{"zero siblings", 12, 25, 0, []int{1, e, 12, e, 25}},
		{"huge siblings MaxInt/2+1", 1, 5, math.MaxInt/2 + 1, []int{1, 2, 3, 4, 5}},
		{"huge siblings 1<<50", 1, 5, 1 << 50, []int{1, 2, 3, 4, 5}},
	}
	for _, c := range cases {
		got := Window(c.cur, c.total, c.sibs)
		var flat []int
		for _, it := range got {
			if it.Ellipsis {
				if it.Number != 0 {
					t.Errorf("%s: ellipsis has Number %d", c.name, it.Number)
				}
				flat = append(flat, e)
			} else {
				flat = append(flat, it.Number)
			}
		}
		if len(flat) != len(c.want) {
			t.Errorf("%s: got %v want %v", c.name, flat, c.want)
			continue
		}
		for i := range flat {
			if flat[i] != c.want[i] {
				t.Errorf("%s: got %v want %v", c.name, flat, c.want)
				break
			}
		}
	}
}
