package model

// Draw represents a single lottery drawing.
type Draw struct {
	Date      string `json:"date"`
	Weekday   string `json:"weekday"`
	Numbers   []int  `json:"numbers"`
	Superzahl int    `json:"superzahl"`
}

// TopNumber represents aggregated stats for most frequent numbers.
type TopNumber struct {
	Number int `json:"number"`
	Count  int `json:"count"`
}

// Stats contains aggregated information about draws.
type Stats struct {
	Counts          map[int]int `json:"counts"`
	Top             []TopNumber `json:"top"`
	SuperzahlCounts map[int]int `json:"superzahlCounts,omitempty"`
}

// DrawsResponse collects draws for a year alongside statistics.
type DrawsResponse struct {
	Year  int    `json:"year"`
	Draws []Draw `json:"draws"`
	Stats Stats  `json:"stats"`
}
