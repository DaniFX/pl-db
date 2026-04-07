package models

import "time"

// PLProduct gestisce l'anagrafica e le specifiche (Pilastro B)
type PLProduct struct {
	ID        string            `json:"id" firestore:"id"` // EAN/GTIN
	Name      string            `json:"name" firestore:"name"`
	Brand     string            `json:"brand" firestore:"brand"`
	Specs     map[string]string `json:"specs" firestore:"specs"`
	UpdatedAt time.Time         `json:"updatedAt" firestore:"updatedAt"`
}

// PLPrice gestisce lo storico prezzi (Pilastro B)
type PLPrice struct {
	ProductID string    `json:"productId" firestore:"productId"`
	Source    string    `json:"source" firestore:"source"`
	Value     float64   `json:"value" firestore:"value"`
	Currency  string    `json:"currency" firestore:"currency"`
	URL       string    `json:"url" firestore:"url"`
	FetchedAt time.Time `json:"fetchedAt" firestore:"fetchedAt"`
}

// PLAttachment gestisce manuali e schede tecniche (Pilastro C)
type PLAttachment struct {
	ProductID string `json:"productId" firestore:"productId"`
	Type      string `json:"type" firestore:"type"` // manual, datasheet, etc.
	URL       string `json:"url" firestore:"url"`
	IsLocal   bool   `json:"isLocal" firestore:"isLocal"`
}
