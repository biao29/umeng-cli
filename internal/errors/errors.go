package errors

import "fmt"

const (
	ExitOK       = 0
	ExitUsage    = 1
	ExitNotFound = 2
	ExitAuth     = 3
	ExitNetwork  = 6
	ExitAPI      = 7
)

type CLIError struct {
	Code     int
	CodeName string
	Message  string
	Hint     string
	Cause    error
}

func (e *CLIError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *CLIError) Unwrap() error {
	return e.Cause
}

func NewUsageError(msg string) *CLIError {
	return &CLIError{Code: ExitUsage, CodeName: "usage", Message: msg}
}

func NewNotFoundError(resource, identifier string) *CLIError {
	return &CLIError{
		Code:     ExitNotFound,
		CodeName: "not_found",
		Message:  fmt.Sprintf("%s '%s' 未找到", resource, identifier),
		Hint:     "运行 'umeng apps' 查看可用应用",
	}
}

func NewAuthError(msg string) *CLIError {
	return &CLIError{
		Code:     ExitAuth,
		CodeName: "auth",
		Message:  msg,
		Hint:     "运行 'umeng config set api_key <key>' 和 'umeng config set api_security <secret>' 或设置 UMENG_API_KEY / UMENG_API_SECURITY 环境变量",
	}
}

func NewNetworkError(cause error) *CLIError {
	return &CLIError{
		Code:     ExitNetwork,
		CodeName: "network",
		Message:  "网络连接失败",
		Hint:     "请检查网络连接",
		Cause:    cause,
	}
}

func NewAPIError(status int, msg string) *CLIError {
	code := ExitAPI
	codeName := "api"
	if status == 401 || status == 403 {
		code = ExitAuth
		codeName = "auth"
	} else if status == 404 {
		code = ExitNotFound
		codeName = "not_found"
	}
	return &CLIError{
		Code:     code,
		CodeName: codeName,
		Message:  msg,
	}
}
