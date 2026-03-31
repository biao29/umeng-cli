package api

import (
	"testing"
)

func TestSignPath(t *testing.T) {
	got := SignPath("umeng.uapp.getAppList", "1000001")
	want := "param2/1/com.umeng.uapp/umeng.uapp.getAppList/1000001"
	if got != want {
		t.Errorf("SignPath = %q, want %q", got, want)
	}
}

func TestRequestPath(t *testing.T) {
	got := RequestPath("umeng.uapp.getAppList", "1000001")
	want := "/openapi/param2/1/com.umeng.uapp/umeng.uapp.getAppList/1000001"
	if got != want {
		t.Errorf("RequestPath = %q, want %q", got, want)
	}
}

func TestGenerateSignature_EmptyParams(t *testing.T) {
	sig := GenerateSignature("fake_secret_key", "param2/1/com.umeng.uapp/umeng.uapp.getAllAppData/1000001", map[string]string{
		"_aop_datePattern": "yyyy-MM-dd HH:mm:ss",
	})
	if sig == "" {
		t.Error("signature should not be empty")
	}
	if len(sig) != 40 {
		t.Errorf("HMAC-SHA1 hex should be 40 chars, got %d", len(sig))
	}
}

func TestGenerateSignature_ParamOrder(t *testing.T) {
	path := "param2/1/com.umeng.uapp/umeng.uapp.getAppList/1000001"

	// Same params in different insertion order should produce same signature
	params1 := map[string]string{"page": "1", "perPage": "100", "_aop_datePattern": "yyyy-MM-dd HH:mm:ss"}
	params2 := map[string]string{"_aop_datePattern": "yyyy-MM-dd HH:mm:ss", "perPage": "100", "page": "1"}

	sig1 := GenerateSignature("fake_secret_key", path, params1)
	sig2 := GenerateSignature("fake_secret_key", path, params2)

	if sig1 != sig2 {
		t.Errorf("signatures should match regardless of insertion order:\n  sig1=%s\n  sig2=%s", sig1, sig2)
	}
}

func TestGenerateSignature_DifferentSecurity(t *testing.T) {
	path := "param2/1/com.umeng.uapp/test/123"
	params := map[string]string{"key": "value"}

	sig1 := GenerateSignature("secret1", path, params)
	sig2 := GenerateSignature("secret2", path, params)

	if sig1 == sig2 {
		t.Error("different secrets should produce different signatures")
	}
}

func TestGenerateSignature_UppercaseHex(t *testing.T) {
	sig := GenerateSignature("test", "path", map[string]string{"k": "v"})
	for _, c := range sig {
		if c >= 'a' && c <= 'f' {
			t.Errorf("signature should be uppercase hex, got %q", sig)
			break
		}
	}
}
