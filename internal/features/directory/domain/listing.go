package domain

import "time"

// ServiceCategory is a speciality/category for directory listings, scoped to a
// condominium and maintained by the syndic (spec FR-011).
type ServiceCategory struct {
	CreatedAt     time.Time
	UpdatedAt     time.Time
	ID            string
	CondominiumID string
	Name          string
	Active        bool
}

// ServiceProviderListing is a recommended service professional submitted by a
// resident (spec US1).
type ServiceProviderListing struct {
	CreatedAt             time.Time
	UpdatedAt             time.Time
	PhoneDigits           string
	CategoryName          string
	Name                  string
	Phone                 string
	ID                    string
	Notes                 string
	RecommendedByUnitID   string
	RecommendedByUnitCode string
	SubmittedBy           string
	CategoryID            string
	CondominiumID         string
}
