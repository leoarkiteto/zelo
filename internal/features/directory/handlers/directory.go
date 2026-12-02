package handlers

import (
	"errors"
	"net/http"
	"slices"

	"github.com/leoarkiteto/zelo/internal/features/directory/domain"
	"github.com/leoarkiteto/zelo/internal/features/directory/services"
	"github.com/leoarkiteto/zelo/internal/features/directory/templates"
	"github.com/leoarkiteto/zelo/internal/shared/httpx"
	"github.com/leoarkiteto/zelo/internal/shared/i18n"
	"github.com/leoarkiteto/zelo/internal/shared/model"
	"github.com/leoarkiteto/zelo/internal/shared/pagination"
	molecules "github.com/leoarkiteto/zelo/internal/shared/templates/molecules"
)

// directoryGET renders the directory list with search and category filters.
func (h *Handler) directoryGET(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	categoryID := r.URL.Query().Get("category")
	data, err := h.directoryData(r, q, categoryID, flashMessage(r, i18n.LanguageFrom(r.Context())))
	if err != nil {
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.load_listings"),
			http.StatusInternalServerError,
		)
		return
	}
	httpx.Render(w, r, templates.DirectoryPage(data))
}

// directoryNewGET renders the listing submission form.
func (h *Handler) directoryNewGET(w http.ResponseWriter, r *http.Request) {
	data, err := h.listingFormData(r, templates.ListingFormValues{}, false, "", "", "")
	if err != nil {
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.load_listings"),
			http.StatusInternalServerError,
		)
		return
	}
	httpx.Render(w, r, templates.ListingFormPage(data))
}

// directoryCreatePOST validates and stores a new listing.
func (h *Handler) directoryCreatePOST(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	sess := httpx.CurrentSession(r)
	values := templates.ListingFormValues{
		Name:       r.FormValue("name"),
		CategoryID: r.FormValue("category_id"),
		Phone:      r.FormValue("phone"),
		Notes:      r.FormValue("notes"),
	}
	in := services.ListingInput{
		Name:             values.Name,
		CategoryID:       values.CategoryID,
		Phone:            values.Phone,
		Notes:            values.Notes,
		ConfirmDuplicate: r.FormValue("confirm_duplicate") == "1",
	}

	_, duplicate, err := h.deps.DirectoryListings.CreateListing(
		r.Context(),
		u.ID,
		sess.CondominiumID,
		in,
	)
	switch {
	case duplicate:
		h.renderListingForm(w, r, values, false, "",
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.duplicate"))
		return
	case errors.Is(err, services.ErrNoUnit):
		h.renderListingForm(
			w,
			r,
			values,
			false,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.no_unit"),
			"",
		)
		return
	case errors.Is(err, services.ErrInvalidCategory):
		h.renderListingForm(
			w,
			r,
			values,
			false,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.category"),
			"",
		)
		return
	case errors.Is(err, services.ErrInvalidPhone):
		h.renderListingForm(
			w,
			r,
			values,
			false,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.phone"),
			"",
		)
		return
	case errors.Is(err, services.ErrInvalidListing):
		h.renderListingForm(
			w,
			r,
			values,
			false,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.required"),
			"",
		)
		return
	case err != nil:
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.create_listing"),
			http.StatusInternalServerError,
		)
		return
	}
	http.Redirect(w, r, "/directory?flash=listing-created", http.StatusSeeOther)
}

// directoryEditGET renders the syndic edit form for a listing.
func (h *Handler) directoryEditGET(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	listing, err := h.directoryListingForCondominium(r, id)
	if err != nil {
		httpx.RenderError(
			w,
			r,
			http.StatusNotFound,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.listing_gone"),
		)
		return
	}
	values := templates.ListingFormValues{
		Name:       listing.Name,
		CategoryID: listing.CategoryID,
		Phone:      listing.Phone,
		Notes:      listing.Notes,
	}
	data, err := h.listingFormData(r, values, true, listing.ID, "", "")
	if err != nil {
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.load_listings"),
			http.StatusInternalServerError,
		)
		return
	}
	httpx.Render(w, r, templates.ListingFormPage(data))
}

// directoryEditPOST updates a listing (syndic moderation).
func (h *Handler) directoryEditPOST(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	u := httpx.CurrentUser(r)
	sess := httpx.CurrentSession(r)
	values := templates.ListingFormValues{
		Name:       r.FormValue("name"),
		CategoryID: r.FormValue("category_id"),
		Phone:      r.FormValue("phone"),
		Notes:      r.FormValue("notes"),
	}
	err := h.deps.DirectoryListings.EditListing(
		r.Context(),
		u.ID,
		id,
		sess.CondominiumID,
		services.ListingInput{
			Name: values.Name, CategoryID: values.CategoryID, Phone: values.Phone, Notes: values.Notes,
		},
	)
	switch {
	case errors.Is(err, services.ErrNotFound):
		httpx.RenderError(
			w,
			r,
			http.StatusNotFound,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.listing_gone"),
		)
		return
	case errors.Is(err, services.ErrInvalidCategory):
		h.renderListingForm(
			w,
			r,
			values,
			true,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.category"),
			"",
		)
		return
	case errors.Is(err, services.ErrInvalidPhone):
		h.renderListingForm(
			w,
			r,
			values,
			true,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.phone"),
			"",
		)
		return
	case errors.Is(err, services.ErrInvalidListing):
		h.renderListingForm(
			w,
			r,
			values,
			true,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.required"),
			"",
		)
		return
	case err != nil:
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.update_listing"),
			http.StatusInternalServerError,
		)
		return
	}
	http.Redirect(w, r, "/directory?flash=listing-updated", http.StatusSeeOther)
}

// directoryDeleteConfirmGET renders the delete confirmation page.
func (h *Handler) directoryDeleteConfirmGET(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	listing, err := h.directoryListingForCondominium(r, id)
	if err != nil {
		httpx.RenderError(
			w,
			r,
			http.StatusNotFound,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.listing_gone"),
		)
		return
	}
	shell, err := httpx.ShellData(r, h.deps.Roles, "/directory")
	if err != nil {
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.load_session"),
			http.StatusInternalServerError,
		)
		return
	}
	httpx.Render(w, r, templates.DeleteConfirmPage(templates.DeleteConfirmData{
		Shell:   shell,
		Locale:  i18n.LanguageFrom(r.Context()),
		CSRF:    httpx.CurrentSession(r).CSRFToken,
		Listing: listingView(listing),
	}))
}

// directoryDeletePOST deletes a listing (syndic moderation).
func (h *Handler) directoryDeletePOST(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	u := httpx.CurrentUser(r)
	sess := httpx.CurrentSession(r)
	if err := h.deps.DirectoryListings.DeleteListing(r.Context(), u.ID, id, sess.CondominiumID); err != nil {
		if errors.Is(err, services.ErrNotFound) {
			httpx.RenderError(
				w,
				r,
				http.StatusNotFound,
				i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.listing_gone"),
			)
			return
		}
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.delete_listing"),
			http.StatusInternalServerError,
		)
		return
	}
	http.Redirect(w, r, "/directory?flash=listing-deleted", http.StatusSeeOther)
}

// categoriesGET renders the syndic category management page.
func (h *Handler) categoriesGET(w http.ResponseWriter, r *http.Request) {
	data, err := h.categoriesData(r, "", flashMessage(r, i18n.LanguageFrom(r.Context())))
	if err != nil {
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.load_categories"),
			http.StatusInternalServerError,
		)
		return
	}
	httpx.Render(w, r, templates.CategoriesPage(data))
}

// categoriesCreatePOST adds a category.
func (h *Handler) categoriesCreatePOST(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	sess := httpx.CurrentSession(r)
	name := r.FormValue("name")
	if _, err := h.deps.DirectoryCategories.CreateCategory(r.Context(), u.ID, sess.CondominiumID, name); err != nil {
		if errors.Is(err, services.ErrDuplicate) {
			h.renderCategoriesWithError(
				w,
				r,
				i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.category_duplicate"),
			)
			return
		}
		if errors.Is(err, services.ErrInvalidListing) {
			h.renderCategoriesWithError(
				w,
				r,
				i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.category_name"),
			)
			return
		}
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.add_category"),
			http.StatusInternalServerError,
		)
		return
	}
	http.Redirect(w, r, "/directory/categories?flash=category-added", http.StatusSeeOther)
}

// categoriesRenamePOST renames a category.
func (h *Handler) categoriesRenamePOST(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	sess := httpx.CurrentSession(r)
	id := r.PathValue("id")
	name := r.FormValue("name")
	if err := h.deps.DirectoryCategories.RenameCategory(r.Context(), u.ID, id, sess.CondominiumID, name); err != nil {
		switch {
		case errors.Is(err, services.ErrNotFound):
			httpx.RenderError(
				w,
				r,
				http.StatusNotFound,
				i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.category_gone"),
			)
		case errors.Is(err, services.ErrDuplicate):
			h.renderCategoriesWithError(
				w,
				r,
				i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.category_duplicate"),
			)
		case errors.Is(err, services.ErrInvalidListing):
			h.renderCategoriesWithError(
				w,
				r,
				i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.category_name"),
			)
		default:
			http.Error(
				w,
				i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.rename_category"),
				http.StatusInternalServerError,
			)
		}
		return
	}
	http.Redirect(w, r, "/directory/categories?flash=category-renamed", http.StatusSeeOther)
}

// categoriesDeactivatePOST deactivates a category.
func (h *Handler) categoriesDeactivatePOST(w http.ResponseWriter, r *http.Request) {
	u := httpx.CurrentUser(r)
	sess := httpx.CurrentSession(r)
	id := r.PathValue("id")
	if err := h.deps.DirectoryCategories.DeactivateCategory(r.Context(), u.ID, id, sess.CondominiumID); err != nil {
		if errors.Is(err, services.ErrNotFound) {
			httpx.RenderError(
				w,
				r,
				http.StatusNotFound,
				i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.category_gone"),
			)
			return
		}
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.deactivate_category"),
			http.StatusInternalServerError,
		)
		return
	}
	http.Redirect(w, r, "/directory/categories?flash=category-deactivated", http.StatusSeeOther)
}

// --- shared helpers ---

func (h *Handler) directoryData(
	r *http.Request,
	query, categoryID, flash string,
) (templates.DirectoryPageData, error) {
	sess := httpx.CurrentSession(r)
	shell, err := httpx.ShellData(r, h.deps.Roles, "/directory")
	if err != nil {
		return templates.DirectoryPageData{}, err
	}
	categories, err := h.deps.Categories.ListActiveCategories(r.Context(), sess.CondominiumID)
	if err != nil {
		return templates.DirectoryPageData{}, err
	}
	locale := i18n.LanguageFrom(r.Context())
	listings, page, err := h.deps.DirectoryListings.SearchListingsPage(
		r.Context(),
		sess.CondominiumID,
		query,
		categoryID,
		pagination.Parse(r.URL.Query().Get("page")),
	)
	if err != nil {
		return templates.DirectoryPageData{}, err
	}
	isSyndic, err := h.isSyndic(r)
	if err != nil {
		return templates.DirectoryPageData{}, err
	}
	views := make([]templates.ListingView, 0, len(listings))
	for _, l := range listings {
		views = append(views, listingView(l))
	}
	return templates.DirectoryPageData{
		Shell:            shell,
		Locale:           i18n.LanguageFrom(r.Context()),
		CSRF:             sess.CSRFToken,
		Listings:         views,
		Categories:       categoryOptions(categories),
		Query:            query,
		SelectedCategory: categoryID,
		IsSyndic:         isSyndic,
		Flash:            flash,
		Pagination: molecules.PaginationFrom(
			locale,
			page,
			"/directory",
			r.URL.Query(),
			"page",
		),
	}, nil
}

func (h *Handler) renderListingForm(
	w http.ResponseWriter,
	r *http.Request,
	values templates.ListingFormValues,
	isEdit bool,
	errorMsg, duplicateWarning string,
) {
	data, err := h.listingFormData(r, values, isEdit, r.PathValue("id"), errorMsg, duplicateWarning)
	if err != nil {
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.load_listings"),
			http.StatusInternalServerError,
		)
		return
	}
	w.WriteHeader(http.StatusBadRequest)
	httpx.Render(w, r, templates.ListingFormPage(data))
}

func (h *Handler) listingFormData(
	r *http.Request,
	values templates.ListingFormValues,
	isEdit bool,
	listingID, errorMsg, duplicateWarning string,
) (templates.ListingFormData, error) {
	sess := httpx.CurrentSession(r)
	shell, err := httpx.ShellData(r, h.deps.Roles, "/directory")
	if err != nil {
		return templates.ListingFormData{}, err
	}
	categories, err := h.deps.Categories.ListActiveCategories(r.Context(), sess.CondominiumID)
	if err != nil {
		return templates.ListingFormData{}, err
	}
	return templates.ListingFormData{
		Shell:            shell,
		Locale:           i18n.LanguageFrom(r.Context()),
		CSRF:             sess.CSRFToken,
		Categories:       categoryOptions(categories),
		Values:           values,
		IsEdit:           isEdit,
		ListingID:        listingID,
		Error:            errorMsg,
		DuplicateWarning: duplicateWarning,
	}, nil
}

func (h *Handler) categoriesData(
	r *http.Request,
	errorMsg, flash string,
) (templates.CategoriesPageData, error) {
	sess := httpx.CurrentSession(r)
	shell, err := httpx.ShellData(r, h.deps.Roles, "/directory/categories")
	if err != nil {
		return templates.CategoriesPageData{}, err
	}
	categories, err := h.deps.Categories.ListCategories(r.Context(), sess.CondominiumID)
	if err != nil {
		return templates.CategoriesPageData{}, err
	}
	locale := i18n.LanguageFrom(r.Context())
	pageItems, page := pagination.Slice(categories, pagination.Parse(r.URL.Query().Get("page")))
	views := make([]templates.CategoryView, 0, len(pageItems))
	for _, c := range pageItems {
		views = append(views, templates.CategoryView{ID: c.ID, Name: c.Name, Active: c.Active})
	}
	return templates.CategoriesPageData{
		Shell:      shell,
		Locale:     i18n.LanguageFrom(r.Context()),
		CSRF:       sess.CSRFToken,
		Categories: views,
		Error:      errorMsg,
		Flash:      flash,
		// Fixed list path: this builder also serves POST error re-renders.
		Pagination: molecules.PaginationFrom(
			locale,
			page,
			"/directory/categories",
			r.URL.Query(),
			"page",
		),
	}, nil
}

func (h *Handler) renderCategoriesWithError(
	w http.ResponseWriter,
	r *http.Request,
	message string,
) {
	data, err := h.categoriesData(r, message, "")
	if err != nil {
		http.Error(
			w,
			i18n.T(i18n.LanguageFrom(r.Context()), "directory.error.load_categories"),
			http.StatusInternalServerError,
		)
		return
	}
	w.WriteHeader(http.StatusBadRequest)
	httpx.Render(w, r, templates.CategoriesPage(data))
}

// directoryListingForCondominium loads a listing and verifies it belongs to
// the session's condominium.
func (h *Handler) directoryListingForCondominium(
	r *http.Request,
	id string,
) (domain.ServiceProviderListing, error) {
	listing, err := h.deps.Listings.GetListingByID(r.Context(), id)
	if err != nil {
		return domain.ServiceProviderListing{}, err
	}
	if listing.CondominiumID != httpx.CurrentSession(r).CondominiumID {
		return domain.ServiceProviderListing{}, services.ErrNotFound
	}
	return listing, nil
}

// isSyndic reports whether the current user holds the syndic role.
func (h *Handler) isSyndic(r *http.Request) (bool, error) {
	roles, err := h.deps.Roles.ActiveRolesForUser(
		r.Context(),
		httpx.CurrentUser(r).ID,
		httpx.CurrentSession(r).CondominiumID,
	)
	if err != nil {
		return false, err
	}
	if slices.Contains(roles, model.RoleSyndic) {
		return true, nil
	}
	return false, nil
}

func listingView(l domain.ServiceProviderListing) templates.ListingView {
	return templates.ListingView{
		ID:           l.ID,
		Name:         l.Name,
		CategoryName: l.CategoryName,
		Phone:        l.Phone,
		Notes:        l.Notes,
		UnitCode:     l.RecommendedByUnitCode,
	}
}

func categoryOptions(categories []domain.ServiceCategory) []templates.CategoryOption {
	out := make([]templates.CategoryOption, 0, len(categories))
	for _, c := range categories {
		out = append(out, templates.CategoryOption{ID: c.ID, Name: c.Name})
	}
	return out
}

// flashMessage maps a ?flash= query value to a user-facing confirmation.
func flashMessage(r *http.Request, locale i18n.Language) string {
	switch r.URL.Query().Get("flash") {
	case "listing-created":
		return i18n.T(locale, "directory.flash.created")
	case "listing-updated":
		return i18n.T(locale, "directory.flash.updated")
	case "listing-deleted":
		return i18n.T(locale, "directory.flash.deleted")
	case "category-added":
		return i18n.T(locale, "directory.flash.category_added")
	case "category-renamed":
		return i18n.T(locale, "directory.flash.category_renamed")
	case "category-deactivated":
		return i18n.T(locale, "directory.flash.category_deactivated")
	default:
		return ""
	}
}
