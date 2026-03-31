package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/mattn/go-isatty"
)

// Format represents the output format.
type Format int

const (
	FormatAuto     Format = iota // TTY → Styled, pipe → JSON
	FormatJSON                   // JSON envelope
	FormatStyled                 // Force styled output
	FormatQuiet                  // Data only, no envelope
	FormatCount                  // Just the count
	FormatMarkdown               // Markdown tables
)

// Response is the JSON envelope for all command output.
type Response struct {
	OK          bool         `json:"ok"`
	Data        any          `json:"data"`
	Summary     string       `json:"summary,omitempty"`
	Breadcrumbs []Breadcrumb `json:"breadcrumbs,omitempty"`
	Error       *ErrorData   `json:"error,omitempty"`
}

// ErrorData is the error payload in the JSON envelope.
type ErrorData struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}

// Writer handles format-aware output.
type Writer struct {
	Out           io.Writer
	ErrOut        io.Writer
	Format        Format
	countOverride int
}

// NewWriter creates a Writer with auto-detected format.
func NewWriter(format Format) *Writer {
	w := &Writer{
		Out:    os.Stdout,
		ErrOut: os.Stderr,
		Format: format,
	}
	if format == FormatAuto {
		if isatty.IsTerminal(os.Stdout.Fd()) {
			w.Format = FormatStyled
		} else {
			w.Format = FormatJSON
		}
	}
	if os.Getenv("NO_COLOR") != "" {
		lipgloss.SetHasDarkBackground(false)
	}
	return w
}

// IsJSON returns true if output format is JSON-based.
func (w *Writer) IsJSON() bool {
	return w.Format == FormatJSON || w.Format == FormatQuiet
}

// OK outputs a success response.
func (w *Writer) OK(data any, summary string, breadcrumbs []Breadcrumb) {
	switch w.Format {
	case FormatJSON:
		w.writeJSON(&Response{OK: true, Data: data, Summary: summary, Breadcrumbs: breadcrumbs})
	case FormatQuiet:
		w.writeJSON(data)
	}
}

// Error outputs an error response.
func (w *Writer) Error(code, message, hint string) {
	if w.IsJSON() {
		w.writeJSON(&Response{OK: false, Error: &ErrorData{Code: code, Message: message, Hint: hint}})
		return
	}
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	fmt.Fprintf(w.ErrOut, "%s %s\n", errStyle.Render("错误:"), message)
	if hint != "" {
		hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
		fmt.Fprintf(w.ErrOut, "%s\n", hintStyle.Render("提示: "+hint))
	}
}

// Success outputs a styled success message.
func (w *Writer) Success(msg string) {
	switch w.Format {
	case FormatJSON:
		w.writeJSON(&Response{OK: true, Data: map[string]string{"message": msg}, Summary: msg})
	case FormatQuiet:
		w.writeJSON(map[string]string{"message": msg})
	default:
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
		fmt.Fprintf(w.Out, "%s %s\n", style.Render("✓"), msg)
	}
}

// SetTotalCount sets the total count override for FormatCount mode.
func (w *Writer) SetTotalCount(n int) {
	w.countOverride = n
}

// Table renders data as a styled table or JSON.
func (w *Writer) Table(headers []string, rows [][]string, summary string, breadcrumbs []Breadcrumb) {
	switch w.Format {
	case FormatJSON:
		data := tableToMaps(headers, rows)
		w.writeJSON(&Response{OK: true, Data: data, Summary: summary, Breadcrumbs: breadcrumbs})
	case FormatQuiet:
		data := tableToMaps(headers, rows)
		w.writeJSON(data)
	case FormatCount:
		count := w.countOverride
		if count == 0 {
			count = len(rows)
		}
		fmt.Fprintln(w.Out, count)
	case FormatMarkdown:
		w.writeMarkdownTable(headers, rows)
	default:
		w.writeStyledTable(headers, rows, summary, breadcrumbs)
	}
}

// Detail renders key-value pairs.
func (w *Writer) Detail(fields [][2]string, breadcrumbs []Breadcrumb) {
	switch w.Format {
	case FormatJSON, FormatQuiet:
		m := make(map[string]string, len(fields))
		for _, f := range fields {
			m[f[0]] = f[1]
		}
		if w.Format == FormatJSON {
			w.writeJSON(&Response{OK: true, Data: m})
		} else {
			w.writeJSON(m)
		}
	case FormatMarkdown:
		for _, f := range fields {
			fmt.Fprintf(w.Out, "**%s**: %s\n", f[0], f[1])
		}
	default:
		w.writeStyledDetail(fields, breadcrumbs)
	}
}

func (w *Writer) writeJSON(v any) {
	enc := json.NewEncoder(w.Out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(w.ErrOut, "JSON 编码失败: %v\n", err)
	}
}

func (w *Writer) writeStyledTable(headers []string, rows [][]string, summary string, breadcrumbs []Breadcrumb) {
	if len(rows) == 0 {
		dim := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
		fmt.Fprintln(w.Out, dim.Render("(暂无数据)"))
		return
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("4")).PaddingRight(2)
	cellStyle := lipgloss.NewStyle().PaddingRight(2)
	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderRow(false).
		BorderColumn(false).
		BorderTop(false).
		BorderBottom(false).
		BorderLeft(false).
		BorderRight(false).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return cellStyle
		}).
		Headers(headers...).
		Rows(rows...)

	fmt.Fprintln(w.Out, t)

	if summary != "" {
		dim := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
		fmt.Fprintln(w.Out, dim.Render(summary))
	}
	w.renderBreadcrumbs(breadcrumbs)
}

func (w *Writer) writeStyledDetail(fields [][2]string, breadcrumbs []Breadcrumb) {
	keyStyle := lipgloss.NewStyle().Bold(true).Width(14)
	for _, f := range fields {
		fmt.Fprintf(w.Out, "%s %s\n", keyStyle.Render(f[0]+":"), f[1])
	}
	w.renderBreadcrumbs(breadcrumbs)
}

func (w *Writer) writeMarkdownTable(headers []string, rows [][]string) {
	fmt.Fprintf(w.Out, "| %s |\n", strings.Join(headers, " | "))
	seps := make([]string, len(headers))
	for i := range seps {
		seps[i] = "---"
	}
	fmt.Fprintf(w.Out, "| %s |\n", strings.Join(seps, " | "))
	for _, row := range rows {
		fmt.Fprintf(w.Out, "| %s |\n", strings.Join(row, " | "))
	}
}

func (w *Writer) renderBreadcrumbs(breadcrumbs []Breadcrumb) {
	if len(breadcrumbs) == 0 || w.Format != FormatStyled {
		return
	}
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	fmt.Fprintln(w.Out)
	parts := make([]string, 0, len(breadcrumbs))
	for _, bc := range breadcrumbs {
		parts = append(parts, fmt.Sprintf("%s %s", bc.Cmd, dim.Render("("+bc.Desc+")")))
	}
	fmt.Fprintf(w.Out, "%s %s\n", dim.Render("提示:"), strings.Join(parts, " | "))
}

func tableToMaps(headers []string, rows [][]string) []map[string]string {
	result := make([]map[string]string, 0, len(rows))
	for _, row := range rows {
		m := make(map[string]string, len(headers))
		for i, h := range headers {
			if i < len(row) {
				m[h] = row[i]
			}
		}
		result = append(result, m)
	}
	return result
}
