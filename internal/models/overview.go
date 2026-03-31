package models

type AllAppData struct {
	YesterdayActivityUsers    int `json:"yesterdayActivityUsers"`
	YesterdayNewUsers         int `json:"yesterdayNewUsers"`
	YesterdayUniqNewUsers     int `json:"yesterdayUniqNewUsers"`
	YesterdayUniqActiveUsers  int `json:"yesterdayUniqActiveUsers"`
	YesterdayLaunches         int `json:"yesterdayLaunches"`
	TodayActivityUsers        int `json:"todayActivityUsers"`
	TodayNewUsers             int `json:"todayNewUsers"`
	TodayLaunches             int `json:"todayLaunches"`
	TotalUsers                int `json:"totalUsers"`
}

type AllAppDataResponse struct {
	AllAppData []AllAppData `json:"allAppData"`
}
