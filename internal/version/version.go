package version

import "fmt"

var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func Short() string {
	return Version
}

func Detailed() string {
	return fmt.Sprintf("rsx %s\ncommit %s\nbuilt %s", Version, Commit, Date)
}
