package models

import "encoding/json"

type ChannelInfo struct {
	Channel       string      `json:"channel"`
	Date          string      `json:"date"`
	ActiveUser    int         `json:"activeUser"`
	NewUser       int         `json:"newUser"`
	TotalUser     int         `json:"totalUser"`
	Launch        int         `json:"launch"`
	Duration      string      `json:"duration"`
	TotalUserRate json.Number `json:"totalUserRate"`
	ID            string      `json:"id"`
}

type ChannelResponse struct {
	ChannelInfos []ChannelInfo `json:"channelInfos"`
	TotalPage    int           `json:"totalPage"`
	Page         int           `json:"page"`
}
