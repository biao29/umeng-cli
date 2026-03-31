package models

type AppInfo struct {
	Appkey    string `json:"appkey"`
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Category  string `json:"category"`
}

type AppListResponse struct {
	AppInfos  []AppInfo `json:"appInfos"`
	TotalPage int       `json:"totalPage"`
	Page      int       `json:"page"`
}
