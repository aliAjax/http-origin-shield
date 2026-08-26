package domain

import "time"

type State string

const (
	Fresh           State = "fresh"
	StaleRevalidate State = "stale-revalidate"
	StaleIfError    State = "stale-if-error"
	Expired         State = "expired"
)

type Metadata struct {
	StoredAt             time.Time     `json:"stored_at"`
	ResponseDate         time.Time     `json:"response_date"`
	FreshFor             time.Duration `json:"fresh_for"`
	InitialAge           time.Duration `json:"initial_age"`
	StaleWhileRevalidate time.Duration `json:"stale_while_revalidate"`
	StaleIfError         time.Duration `json:"stale_if_error"`
	MustRevalidate       bool          `json:"must_revalidate"`
}

type Evaluation struct {
	State    State
	Age      time.Duration
	StaleFor time.Duration
}
