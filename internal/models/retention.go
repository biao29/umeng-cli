package models

type RetentionInfo struct {
	Date             string    `json:"date"`
	TotalInstallUser int       `json:"totalInstallUser"`
	RetentionRate    []float64 `json:"retentionRate"`
}

type RetentionResponse struct {
	RetentionInfo []RetentionInfo `json:"retentionInfo"`
}
