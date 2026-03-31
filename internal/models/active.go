package models

type CountValue struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

type CountData struct {
	Date       string       `json:"date"`
	Value      int          `json:"value"`
	DailyValue []CountValue `json:"dailyValue"`
}

type ActiveUserResponse struct {
	ActiveUserInfo []CountData `json:"activeUserInfo"`
}

type NewUserResponse struct {
	NewUserInfo []CountData `json:"newUserInfo"`
}

type LaunchResponse struct {
	LaunchInfo []CountData `json:"launchInfo"`
}
