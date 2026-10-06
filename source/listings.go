package source

import "encoding/json"

// Listing is the structured Simplify/Pitt CSC feed shape. DatePosted is a Unix
// timestamp for addition to the source, not the employer's publication date.
type Listing struct {
	ID         string   `json:"id"`
	Company    string   `json:"company_name"`
	Role       string   `json:"title"`
	Category   string   `json:"category"`
	Active     bool     `json:"active"`
	Visible    bool     `json:"is_visible"`
	Terms      []string `json:"terms"`
	Locations  []string `json:"locations"`
	DatePosted int64    `json:"date_posted"`
	URL        string   `json:"url"`
}

func Parse(data []byte) ([]Listing, error) {
	var records []Listing
	err := json.Unmarshal(data, &records)
	return records, err
}
