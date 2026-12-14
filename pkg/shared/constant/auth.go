package constant

const (
	// HeaderInternalKey is the HTTP header carrying the internal service key.
	HeaderInternalKey = "X-Internal-Key"

	// InternalServiceKey is a fixed key for protected API endpoints.
	// Future improvement: load/validate this dynamically from the database.
	InternalServiceKey = "dataon-org-chart-internal-key"
)
