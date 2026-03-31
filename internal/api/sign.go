package api

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

const (
	apiHost   = "gateway.open.umeng.com"
	namespace = "com.umeng.uapp"
	apiVer    = 1
)

// SignPath builds the signature path for a given API method.
func SignPath(method, apiKey string) string {
	return fmt.Sprintf("param2/%d/%s/%s/%s", apiVer, namespace, method, apiKey)
}

// RequestPath builds the HTTP request path.
func RequestPath(method, apiKey string) string {
	return fmt.Sprintf("/openapi/param2/%d/%s/%s/%s", apiVer, namespace, method, apiKey)
}

// GenerateSignature computes HMAC-SHA1 signature.
// Algorithm: HMAC-SHA1(apiSecurity, signPath + sorted(key+value pairs)) → uppercase hex.
func GenerateSignature(apiSecurity, path string, params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	sb.WriteString(path)
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString(params[k])
	}

	mac := hmac.New(sha1.New, []byte(apiSecurity))
	mac.Write([]byte(sb.String()))
	return strings.ToUpper(hex.EncodeToString(mac.Sum(nil)))
}
