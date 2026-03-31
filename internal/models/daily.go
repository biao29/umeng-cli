package models

type DailyData struct {
	Date          string `json:"date"`
	NewUsers      int    `json:"newUsers"`
	TotalUsers    int    `json:"totalUsers"`
	ActivityUsers int    `json:"activityUsers"`
	Launches      int    `json:"launches"`
	PayUsers      int    `json:"payUsers"`
}

type DailyDataResponse struct {
	DailyData DailyData `json:"dailyData"`
}
