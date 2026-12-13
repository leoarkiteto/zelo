package i18n

// Pagination area: the shared list pagination navigation (pagination.*).
func init() {
	registerArea("pagination", enPagination, ptbrPagination, ptptPagination)
}

var enPagination = map[MessageKey]string{
	"pagination.label":    "Pagination",
	"pagination.page_of":  "Page %d of %d",
	"pagination.previous": "Back",
	"pagination.next":     "Next",
	"pagination.first":    "First",
	"pagination.last":     "Last",
	"pagination.page_n":   "Page %d",
}

var ptbrPagination = map[MessageKey]string{
	"pagination.label":    "Paginação",
	"pagination.page_of":  "Página %d de %d",
	"pagination.previous": "Anterior",
	"pagination.next":     "Próxima",
	"pagination.first":    "Primeira",
	"pagination.last":     "Última",
	"pagination.page_n":   "Página %d",
}

var ptptPagination = map[MessageKey]string{
	"pagination.label":    "Paginação",
	"pagination.page_of":  "Página %d de %d",
	"pagination.previous": "Anterior",
	"pagination.next":     "Seguinte",
	"pagination.first":    "Primeira",
	"pagination.last":     "Última",
	"pagination.page_n":   "Página %d",
}
