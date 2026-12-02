package domain

import "time"

// Supplier is a Fornecedor of one condominium (FR-5).
type Supplier struct {
	CreatedAt     time.Time
	UpdatedAt     time.Time
	ID            string
	CondominiumID string
	Name          string
	NIF           string
	Country       string
	Address       string
	PostalCode    string
	Locality      string
	Email         string
	Phone         string
}

// Line is one Linha da fatura. For compra de produtos (a product line) the
// base is computed from QuantityMilli, UnitPriceCents and DiscountCents; for
// the other expense types BaseCents is the amount given by the user. See
// IsProductLine.
type Line struct {
	Description     string
	Product         string
	Reference       string
	Unit            string
	Treatment       VATTreatment
	ExemptionCode   string
	ExemptionReason string
	QuantityMilli   int64
	UnitPriceCents  int64
	DiscountCents   int64
	BaseCents       int64
	RateBP          int
}

// TaxBucket is one row of the per-rate VAT breakdown (FR-13). Exempt and
// reverse-charge lines form their own buckets with RateBP 0.
type TaxBucket struct {
	Treatment VATTreatment
	RateBP    int
	BaseCents int64
	VATCents  int64
}

// Totals are always computed from the lines by ComputeTotals (FR-13, FR-14).
type Totals struct {
	Taxes            []TaxBucket
	GrossCents       int64
	DiscountCents    int64
	BaseCents        int64
	VATCents         int64
	TotalCents       int64
	WithholdingCents int64
	PayableCents     int64
}

// ServiceDetails are the optional fields of a prestação de serviços (FR-10).
// The project is a common field of Invoice.
type ServiceDetails struct {
	Description string
	StartDate   *time.Time
	EndDate     *time.Time
	Contract    string
}

// MonthlyDetails are the optional fields of a despesa mensal (FR-10).
type MonthlyDetails struct {
	ServiceType      string
	BillingPeriod    string
	StartDate        *time.Time
	EndDate          *time.Time
	ContractNumber   string
	MeterID          string
	CPE              string
	CUI              string
	ConsumptionPlace string
	Recurring        bool
}

// Payment is one Pagamento da fatura (FR-15). Justification is set when it
// exceeded the valor a pagar (FR-17).
type Payment struct {
	Date          time.Time
	CreatedAt     time.Time
	ID            string
	InvoiceID     string
	Method        PaymentMethod
	Reference     string
	BankAccount   string
	Justification string
	CreatedBy     string
	AmountCents   int64
}

// Attachment is a stored file of an invoice (FR-25).
type Attachment struct {
	CreatedAt    time.Time
	ID           string
	InvoiceID    string
	OriginalName string
	StoredPath   string
	ContentType  string
	CreatedBy    string
	SizeBytes    int64
}

// Invoice is a Fatura received from a Fornecedor. Totals, Taxes and Lines are
// derived; persistence writes the header totals only from ComputeTotals.
type Invoice struct {
	UpdatedAt         time.Time
	CreatedAt         time.Time
	OperationDate     *time.Time
	DeletedAt         *time.Time
	AnnulledAt        *time.Time
	Supplier          *Supplier
	IssueDate         *time.Time
	DueDate           *time.Time
	Service           ServiceDetails
	CostCenter        string
	DocumentType      DocumentType
	Number            string
	Description       string
	DueJustification  string
	Category          Category
	Project           string
	ID                string
	ReferencePeriod   string
	Notes             string
	FiscalRegion      FiscalRegion
	ExpenseType       ExpenseType
	UpdatedBy         string
	CreatedBy         string
	CondominiumID     string
	OriginalInvoiceID string
	State             State
	IdempotencyKey    string
	AnnulReason       string
	SupplierID        string
	Monthly           MonthlyDetails
	Attachments       []Attachment
	Payments          []Payment
	Lines             []Line
	Totals            Totals
}

// PaidCents sums the payments of the invoice.
func (i Invoice) PaidCents() int64 {
	var sum int64
	for _, p := range i.Payments {
		sum += p.AmountCents
	}
	return sum
}
