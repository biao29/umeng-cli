package output

import "fmt"

// FormatNumber formats an integer with thousands separators.
func FormatNumber(n int) string {
	if n < 0 {
		return "-" + FormatNumber(-n)
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var result []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(c))
	}
	return string(result)
}

// FormatPercent formats a float as a percentage string.
func FormatPercent(f float64) string {
	if f == 0 {
		return "0%"
	}
	return fmt.Sprintf("%.2f%%", f)
}

// FormatRetentionRates formats retention rates as percentage strings.
// Returns "-" for missing values.
func FormatRetentionRates(rates []float64, count int) []string {
	result := make([]string, count)
	for i := 0; i < count; i++ {
		if i < len(rates) && rates[i] > 0 {
			result[i] = FormatPercent(rates[i])
		} else {
			result[i] = "-"
		}
	}
	return result
}

// PlatformLabel returns a human-readable platform name.
func PlatformLabel(platform string) string {
	switch platform {
	case "iphone", "ios":
		return "iPhone"
	case "android":
		return "Android"
	case "mini_wechat":
		return "小程序"
	default:
		return platform
	}
}
