package version

var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func UserAgent() string {
	return "umeng-cli/" + Version
}
