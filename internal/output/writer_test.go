package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestNewWriter_FormatJSON(t *testing.T) {
	w := NewWriter(FormatJSON)
	if !w.IsJSON() {
		t.Error("IsJSON() should be true for FormatJSON")
	}
}

func TestNewWriter_FormatQuiet(t *testing.T) {
	w := NewWriter(FormatQuiet)
	if !w.IsJSON() {
		t.Error("IsJSON() should be true for FormatQuiet")
	}
}

func TestNewWriter_FormatStyled(t *testing.T) {
	w := NewWriter(FormatStyled)
	if w.IsJSON() {
		t.Error("IsJSON() should be false for FormatStyled")
	}
}

func TestWriter_OK_JSON(t *testing.T) {
	var buf bytes.Buffer
	w := &Writer{Out: &buf, ErrOut: &buf, Format: FormatJSON}
	w.OK(map[string]string{"name": "test"}, "测试摘要", nil)

	var resp Response
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	if !resp.OK {
		t.Error("ok should be true")
	}
	if resp.Summary != "测试摘要" {
		t.Errorf("summary = %q", resp.Summary)
	}
}

func TestWriter_Error_JSON(t *testing.T) {
	var buf bytes.Buffer
	w := &Writer{Out: &buf, ErrOut: &buf, Format: FormatJSON}
	w.Error("auth", "认证失败", "请配置凭证")

	var resp Response
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	if resp.OK {
		t.Error("ok should be false")
	}
	if resp.Error.Code != "auth" {
		t.Errorf("error.code = %q", resp.Error.Code)
	}
}

func TestWriter_Error_Styled(t *testing.T) {
	var buf bytes.Buffer
	w := &Writer{Out: &buf, ErrOut: &buf, Format: FormatStyled}
	w.Error("auth", "认证失败", "请配置凭证")
	if !strings.Contains(buf.String(), "认证失败") {
		t.Error("should contain error message")
	}
}

func TestWriter_Table_JSON(t *testing.T) {
	var buf bytes.Buffer
	w := &Writer{Out: &buf, ErrOut: &buf, Format: FormatJSON}
	w.Table([]string{"ID", "名称"}, [][]string{{"1", "测试"}}, "共 1 条", nil)

	var resp Response
	if err := json.Unmarshal(buf.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	if !resp.OK {
		t.Error("ok should be true")
	}
}

func TestWriter_Table_Count(t *testing.T) {
	var buf bytes.Buffer
	w := &Writer{Out: &buf, ErrOut: &buf, Format: FormatCount}
	w.Table([]string{"ID"}, [][]string{{"1"}, {"2"}, {"3"}}, "", nil)
	if strings.TrimSpace(buf.String()) != "3" {
		t.Errorf("count = %q, want 3", buf.String())
	}
}

func TestWriter_Table_Markdown(t *testing.T) {
	var buf bytes.Buffer
	w := &Writer{Out: &buf, ErrOut: &buf, Format: FormatMarkdown}
	w.Table([]string{"ID", "名称"}, [][]string{{"1", "测试"}}, "", nil)
	out := buf.String()
	if !strings.Contains(out, "| ID | 名称 |") {
		t.Error("should contain header")
	}
	if !strings.Contains(out, "| 1 | 测试 |") {
		t.Error("should contain data row")
	}
}

func TestWriter_Table_Empty(t *testing.T) {
	var buf bytes.Buffer
	w := &Writer{Out: &buf, ErrOut: &buf, Format: FormatStyled}
	w.Table([]string{"ID"}, nil, "", nil)
	if !strings.Contains(buf.String(), "暂无数据") {
		t.Error("empty table should show placeholder")
	}
}
