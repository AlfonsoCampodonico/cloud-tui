package model

// Domain represents a Laravel Cloud domain.
type Domain struct {
	ID                string
	Domain            string
	Status            string
	CertificateStatus string
}
