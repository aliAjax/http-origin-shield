package domain

type Request struct {
	Tenant       string `json:"tenant"`
	URLPrefix    string `json:"url_prefix"`
	SurrogateKey string `json:"surrogate_key"`
	DryRun       bool   `json:"dry_run"`
}
type Result struct {
	Matched int      `json:"matched"`
	Deleted int      `json:"deleted"`
	Keys    []string `json:"keys,omitempty"`
}

func (r Request) Validate() error { return nil }
