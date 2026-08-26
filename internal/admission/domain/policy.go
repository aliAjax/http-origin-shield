package domain

type Decision struct {
	Admit     bool
	Reason    string
	Frequency uint64
}
type Policy struct {
	MinimumFrequency   uint64
	MaximumObjectBytes int64
}
