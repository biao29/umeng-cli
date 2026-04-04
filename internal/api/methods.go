package api

import (
	"encoding/json"
	"fmt"

	"github.com/biao29/umeng-cli/internal/models"
)

// Option is a functional option for API methods.
type Option func(map[string]string)

func WithPeriodType(p string) Option    { return func(m map[string]string) { m["periodType"] = p } }
func WithChannel(c string) Option       { return func(m map[string]string) { m["channel"] = c } }
func WithVersion(v string) Option       { return func(m map[string]string) { m["version"] = v } }
func WithStatType(s string) Option      { return func(m map[string]string) { m["statType"] = s } }
func WithRetentionType(t string) Option { return func(m map[string]string) { m["type"] = t } }

func applyOptions(params map[string]string, opts []Option) {
	for _, opt := range opts {
		opt(params)
	}
}

// GetAppList returns the list of apps.
func (c *Client) GetAppList(page, perPage int) (*models.AppListResponse, error) {
	resp, err := c.Call("umeng.uapp.getAppList", map[string]string{
		"page":    fmt.Sprintf("%d", page),
		"perPage": fmt.Sprintf("%d", perPage),
	})
	if err != nil {
		return nil, err
	}
	var result models.AppListResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析应用列表失败: %w", err)
	}
	return &result, nil
}

// GetAllApps fetches all apps across pages.
func (c *Client) GetAllApps() ([]models.AppInfo, error) {
	var all []models.AppInfo
	page := 1
	for {
		result, err := c.GetAppList(page, 100)
		if err != nil {
			return nil, err
		}
		all = append(all, result.AppInfos...)
		if page >= result.TotalPage {
			break
		}
		page++
	}
	return all, nil
}

// GetAllAppData returns yesterday/today summary for all apps.
func (c *Client) GetAllAppData() ([]models.AllAppData, error) {
	resp, err := c.Call("umeng.uapp.getAllAppData", nil)
	if err != nil {
		return nil, err
	}
	var result models.AllAppDataResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析汇总数据失败: %w", err)
	}
	return result.AllAppData, nil
}

// GetDailyData returns daily stats for a specific app.
func (c *Client) GetDailyData(appkey, date string, opts ...Option) (*models.DailyData, error) {
	params := map[string]string{"appkey": appkey, "date": date}
	applyOptions(params, opts)
	resp, err := c.Call("umeng.uapp.getDailyData", params)
	if err != nil {
		return nil, err
	}
	var result models.DailyDataResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析日统计失败: %w", err)
	}
	return &result.DailyData, nil
}

// GetActiveUsers returns active user counts over a date range.
func (c *Client) GetActiveUsers(appkey, startDate, endDate string, opts ...Option) ([]models.CountData, error) {
	params := map[string]string{"appkey": appkey, "startDate": startDate, "endDate": endDate}
	applyOptions(params, opts)
	resp, err := c.Call("umeng.uapp.getActiveUsers", params)
	if err != nil {
		return nil, err
	}
	var result models.ActiveUserResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析活跃用户失败: %w", err)
	}
	return result.ActiveUserInfo, nil
}

// GetNewUsers returns new user counts over a date range.
func (c *Client) GetNewUsers(appkey, startDate, endDate string, opts ...Option) ([]models.CountData, error) {
	params := map[string]string{"appkey": appkey, "startDate": startDate, "endDate": endDate}
	applyOptions(params, opts)
	resp, err := c.Call("umeng.uapp.getNewUsers", params)
	if err != nil {
		return nil, err
	}
	var result models.NewUserResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析新增用户失败: %w", err)
	}
	return result.NewUserInfo, nil
}

// GetLaunches returns launch counts over a date range.
func (c *Client) GetLaunches(appkey, startDate, endDate string, opts ...Option) ([]models.CountData, error) {
	params := map[string]string{"appkey": appkey, "startDate": startDate, "endDate": endDate}
	applyOptions(params, opts)
	resp, err := c.Call("umeng.uapp.getLaunches", params)
	if err != nil {
		return nil, err
	}
	var result models.LaunchResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析启动次数失败: %w", err)
	}
	return result.LaunchInfo, nil
}

// GetRetentions returns retention rates over a date range.
func (c *Client) GetRetentions(appkey, startDate, endDate string, opts ...Option) ([]models.RetentionInfo, error) {
	params := map[string]string{"appkey": appkey, "startDate": startDate, "endDate": endDate}
	applyOptions(params, opts)
	resp, err := c.Call("umeng.uapp.getRetentions", params)
	if err != nil {
		return nil, err
	}
	var result models.RetentionResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析留存率失败: %w", err)
	}
	return result.RetentionInfo, nil
}

// GetDurations returns usage duration stats.
func (c *Client) GetDurations(appkey, date string, opts ...Option) (*models.DurationResponse, error) {
	params := map[string]string{"appkey": appkey, "date": date}
	applyOptions(params, opts)
	resp, err := c.Call("umeng.uapp.getDurations", params)
	if err != nil {
		return nil, err
	}
	var result models.DurationResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析使用时长失败: %w", err)
	}
	return &result, nil
}

// GetChannelData returns per-channel stats.
func (c *Client) GetChannelData(appkey, date string, page, perPage int, opts ...Option) (*models.ChannelResponse, error) {
	params := map[string]string{
		"appkey":  appkey,
		"date":    date,
		"page":    fmt.Sprintf("%d", page),
		"perPage": fmt.Sprintf("%d", perPage),
	}
	applyOptions(params, opts)
	resp, err := c.Call("umeng.uapp.getChannelData", params)
	if err != nil {
		return nil, err
	}
	var result models.ChannelResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析渠道数据失败: %w", err)
	}
	return &result, nil
}

// GetVersionData returns per-version stats.
func (c *Client) GetVersionData(appkey, date string) (*models.VersionResponse, error) {
	resp, err := c.Call("umeng.uapp.getVersionData", map[string]string{
		"appkey": appkey,
		"date":   date,
	})
	if err != nil {
		return nil, err
	}
	var result models.VersionResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("解析版本数据失败: %w", err)
	}
	return &result, nil
}
