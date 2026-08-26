package domain

import "fmt"

type BaseKey struct{ Tenant, Method, Host, URL, AuthScope string }

func (k BaseKey) String() string {
	return fmt.Sprintf("%s|%s|%s|%s|%s", k.Tenant, k.Method, k.Host, k.URL, k.AuthScope)
}

type VariantKey struct {
	Base        string
	Fingerprint string
}

func (k VariantKey) String() string { return k.Base + "|vary=" + k.Fingerprint }
