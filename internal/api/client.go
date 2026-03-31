package api

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	clierr "github.com/aspect-build/umeng-cli/internal/errors"
	"github.com/aspect-build/umeng-cli/internal/version"
)

// Client is the Umeng Open API HTTP client.
type Client struct {
	APIKey      string
	APISecurity string
	BaseURL     string
	HTTPClient  *http.Client
	Verbose     bool
	MaxRetries  int
}

// NewClient creates a new Umeng API client.
func NewClient(apiKey, apiSecurity string) *Client {
	return &Client{
		APIKey:      apiKey,
		APISecurity: apiSecurity,
		BaseURL:     "https://" + apiHost,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		MaxRetries: 3,
	}
}

// Call invokes a Umeng API method with the given parameters.
func (c *Client) Call(method string, params map[string]string) (json.RawMessage, error) {
	if params == nil {
		params = make(map[string]string)
	}
	params["_aop_datePattern"] = "yyyy-MM-dd HH:mm:ss"

	signPath := SignPath(method, c.APIKey)
	params["_aop_signature"] = GenerateSignature(c.APISecurity, signPath, params)

	reqPath := RequestPath(method, c.APIKey)
	query := url.Values{}
	for k, v := range params {
		query.Set(k, v)
	}
	reqURL := fmt.Sprintf("%s%s?%s", c.BaseURL, reqPath, query.Encode())

	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(math.Pow(2, float64(attempt-1))) * 500 * time.Millisecond
			jitter := time.Duration(rand.Int63n(int64(backoff) / 2))
			time.Sleep(backoff + jitter)
		}

		req, err := http.NewRequest("GET", reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("构建请求失败: %w", err)
		}
		req.Header.Set("User-Agent", version.UserAgent())
		req.Header.Set("Accept", "application/json")

		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			lastErr = clierr.NewNetworkError(err)
			continue
		}

		body, err := func() ([]byte, error) {
				defer resp.Body.Close()
				return io.ReadAll(resp.Body)
			}()
		if err != nil {
			lastErr = fmt.Errorf("读取响应失败: %w", err)
			continue
		}

		if resp.StatusCode >= 500 {
			lastErr = clierr.NewAPIError(resp.StatusCode, fmt.Sprintf("服务器错误 (%d)", resp.StatusCode))
			continue
		}

		if resp.StatusCode >= 400 {
			msg := extractErrorMessage(body, resp.StatusCode)
			return nil, clierr.NewAPIError(resp.StatusCode, msg)
		}

		if len(body) == 0 {
			return json.RawMessage("null"), nil
		}
		return json.RawMessage(body), nil
	}

	return nil, lastErr
}

func extractErrorMessage(body []byte, status int) string {
	var result struct {
		Message string `json:"error_message"`
		Code    string `json:"error_code"`
	}
	if err := json.Unmarshal(body, &result); err == nil && result.Message != "" {
		return result.Message
	}
	bodyStr := strings.TrimSpace(string(body))
	if bodyStr != "" {
		return fmt.Sprintf("HTTP %d: %s", status, bodyStr)
	}
	return fmt.Sprintf("HTTP %d", status)
}
