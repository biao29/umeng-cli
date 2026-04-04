package models

import "encoding/json"

type VersionInfo struct {
	Version       string      `json:"version"`
	Date          string      `json:"date"`
	ActiveUser    int         `json:"activeUser"`
	NewUser       int         `json:"newUser"`
	TotalUser     int         `json:"totalUser"`
	TotalUserRate json.Number `json:"totalUserRate"`
}

type VersionResponse struct {
	VersionInfos []VersionInfo `json:"versionInfos"`
}
