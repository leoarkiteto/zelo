// Package pagination holds the page math shared by every paginated list:
// parsing the `page` query value, clamping it, computing offsets, slicing
// in-memory results and building page links. It performs no I/O.
package pagination

import (
	"net/url"
	"strconv"
)

// PageSize is the number of rows shown per page.
const PageSize = 20

// Page describes one page of a list.
type Page struct {
	Number     int // 1-based, clamped
	Size       int // PageSize unless built with NewSized
	Total      int // total rows under the filter
	TotalPages int // >= 1
}

// Parse converts a raw `page` value to a page number; empty, non-integer or
// values < 1 resolve to 1.
func Parse(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 { // includes range errors from overflowing input
		return 1
	}
	return n
}

// New builds a Page of PageSize rows; see NewSized.
func New(requested, total int) Page { return NewSized(requested, total, PageSize) }

// NewSized builds a Page with the given page size (size < 1 means PageSize),
// clamping requested into [1, TotalPages]. A negative total is treated as 0.
func NewSized(requested, total, size int) Page {
	if size < 1 {
		size = PageSize
	}
	if total < 0 {
		total = 0
	}
	pages := (total + size - 1) / size
	if pages < 1 {
		pages = 1
	}
	n := requested
	if n < 1 {
		n = 1
	}
	if n > pages {
		n = pages
	}
	return Page{Number: n, Size: size, Total: total, TotalPages: pages}
}

// Offset is the number of rows preceding this page.
func (p Page) Offset() int { return (p.Number - 1) * p.Size }

// HasPrev reports whether a previous page exists.
func (p Page) HasPrev() bool { return p.Number > 1 }

// HasNext reports whether a next page exists.
func (p Page) HasNext() bool { return p.Number < p.TotalPages }

// Slice returns the sub-slice of items for the clamped requested page.
func Slice[T any](items []T, requested int) ([]T, Page) {
	p := New(requested, len(items))
	start := p.Offset()
	end := start + p.Size
	if end > len(items) {
		end = len(items)
	}
	if start > end {
		start = end
	}
	return items[start:end], p
}

// URL returns path?query with param set to n, keeping every other param of q
// and dropping "flash". It does not mutate q.
func URL(path string, q url.Values, param string, n int) string {
	out := make(url.Values, len(q)+1)
	for k, v := range q {
		if k == "flash" || k == param {
			continue
		}
		out[k] = append([]string(nil), v...)
	}
	out.Set(param, strconv.Itoa(n))
	return path + "?" + out.Encode()
}
