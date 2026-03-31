package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_Call_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent header missing")
		}
		q := r.URL.Query()
		if q.Get("_aop_signature") == "" {
			t.Error("_aop_signature missing")
		}
		if q.Get("_aop_datePattern") == "" {
			t.Error("_aop_datePattern missing")
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
	}))
	defer server.Close()

	c := NewClient("testkey", "testsecret")
	c.BaseURL = server.URL

	resp, err := c.Call("umeng.uapp.getAppList", map[string]string{"page": "1"})
	if err != nil {
		t.Fatalf("Call failed: %v", err)
	}

	var result map[string]string
	if err := json.Unmarshal(resp, &result); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if result["ok"] != "true" {
		t.Errorf("ok = %q", result["ok"])
	}
}

func TestClient_Call_400(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"error_message":"bad request","error_code":"gw.ParamIllegal"}`))
	}))
	defer server.Close()

	c := NewClient("testkey", "testsecret")
	c.BaseURL = server.URL

	_, err := c.Call("test", nil)
	if err == nil {
		t.Fatal("expected error for 400")
	}
	if err.Error() != "bad request" {
		t.Errorf("error = %q", err.Error())
	}
}

func TestClient_Call_500Retry(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.WriteHeader(500)
			w.Write([]byte(`{"error_message":"server error"}`))
			return
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
	}))
	defer server.Close()

	c := NewClient("testkey", "testsecret")
	c.BaseURL = server.URL

	_, err := c.Call("test", nil)
	if err != nil {
		t.Fatalf("expected success after retry, got: %v", err)
	}
	if calls != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
}

func TestClient_Call_EmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer server.Close()

	c := NewClient("testkey", "testsecret")
	c.BaseURL = server.URL

	resp, err := c.Call("test", nil)
	if err != nil {
		t.Fatalf("Call failed: %v", err)
	}
	if string(resp) != "null" {
		t.Errorf("empty response should be null, got %q", string(resp))
	}
}

func TestExtractErrorMessage(t *testing.T) {
	tests := []struct {
		body   string
		status int
		want   string
	}{
		{`{"error_message":"bad appkey"}`, 400, "bad appkey"},
		{`{}`, 400, "HTTP 400: {}"},
		{``, 500, "HTTP 500"},
	}
	for _, tt := range tests {
		got := extractErrorMessage([]byte(tt.body), tt.status)
		if got != tt.want {
			t.Errorf("extractErrorMessage(%q, %d) = %q, want %q", tt.body, tt.status, got, tt.want)
		}
	}
}
