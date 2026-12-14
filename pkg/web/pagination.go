package web

import "github.com/gofiber/fiber/v2"

const (
	defaultPage  = 1
	defaultLimit = 20
	// maxLimit is the global per-page cap. Every caller of NewPaginationParams
	// is clamped to this; the master "unbounded" mode (see
	// NewMasterPaginationParams) is the only path that skips it, and only
	// when neither page nor limit is supplied at all.
	maxLimit = 100
)

// PaginationParams holds parsed pagination query params.
type PaginationParams struct {
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
	Sort   string `query:"sort"`
	Order  string `query:"order"`
	Search string `query:"search"`
	// Unbounded is true when the caller opted into "return every row" via
	// NewMasterPaginationParams (page+limit both absent from the query
	// string). Offset/limit-skipping in DAOs is gated on `limit <= 0` so
	// they don't need to read this field directly.
	Unbounded bool `query:"-"`
}

// PaginationResponse is included in paginated responses.
type PaginationResponse struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalRows  int64 `json:"total_rows"`
	TotalPages int64 `json:"total_pages"`
}

// NewPaginationParams parses and normalises pagination params from a Fiber
// context. Page defaults to 1, limit defaults to 20 and is hard-clamped to
// the global maxLimit (100). Used by every paginated endpoint except master
// list endpoints — see NewMasterPaginationParams for the unbounded variant.
func NewPaginationParams(ctx *fiber.Ctx) PaginationParams {
	p := PaginationParams{}
	// QueryParser failure → struct keeps zero values; defaulting clamps below.
	_ = ctx.QueryParser(&p)

	if p.Page < 1 {
		p.Page = defaultPage
	}
	if p.Limit < 1 {
		p.Limit = defaultLimit
	}
	if p.Limit > maxLimit {
		p.Limit = maxLimit
	}
	if p.Order != "asc" && p.Order != "desc" {
		p.Order = "desc"
	}

	return p
}

// NewMasterPaginationParams behaves like NewPaginationParams except that
// when neither `page` nor `limit` is present on the query string at all,
// it returns an Unbounded result (Limit=0) meaning "no pagination — return
// every row". The 100-row cap and standard defaults still apply when
// either query key is present, so callers opt into unbounded only by
// omitting both. Reserved for master service list endpoints; master
// reference tables (countries, currencies, languages, banks,
// global_settings) are inherently small and frequently consumed by FE
// dropdowns that want the whole set in one shot.
func NewMasterPaginationParams(ctx *fiber.Ctx) PaginationParams {
	if ctx.Query("page") == "" && ctx.Query("limit") == "" {
		// Order is left at "desc" for parity with the bounded path so any
		// downstream code reading it doesn't trip on an empty value.
		return PaginationParams{Page: 1, Limit: 0, Order: "desc", Unbounded: true}
	}
	return NewPaginationParams(ctx)
}

// Offset calculates the DB offset from page/limit. Unbounded results
// return 0 so a caller that still wires Offset() into a query (e.g.
// future cross-cutting helper) doesn't accidentally skip rows.
func (p PaginationParams) Offset() int {
	if p.Unbounded {
		return 0
	}
	return (p.Page - 1) * p.Limit
}

// BuildPaginationResponse builds the pagination envelope. For unbounded
// results we still emit the envelope (FE consumers destructure it
// unconditionally) with limit=total_rows and a single page.
func BuildPaginationResponse(p PaginationParams, totalRows int64) *PaginationResponse {
	if p.Unbounded {
		return &PaginationResponse{
			Page:       1,
			Limit:      int(totalRows),
			TotalRows:  totalRows,
			TotalPages: 1,
		}
	}
	totalPages := totalRows / int64(p.Limit)
	if totalRows%int64(p.Limit) != 0 {
		totalPages++
	}
	return &PaginationResponse{
		Page:       p.Page,
		Limit:      p.Limit,
		TotalRows:  totalRows,
		TotalPages: totalPages,
	}
}
