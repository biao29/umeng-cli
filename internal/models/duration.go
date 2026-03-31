package models

import "encoding/json"

type DurationInfo struct {
	Name    string      `json:"name"`
	Value   int         `json:"value"`
	Percent json.Number `json:"percent"`
}

type DurationResponse struct {
	DurationInfos []DurationInfo `json:"durationInfos"`
	Average       float64        `json:"average"`
}
