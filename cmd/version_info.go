package cmd

import(
	"runtime"
)

type VersionInfo struct{
	Version string `json:"version"`
	GitCommit string `json:"gitCommit"`
	BuildDate string `json:"buildDate"`
	GoVersion string `json:"goVersion"`
	Platform  string `json:"platform"`
}

var versionInfo = VersionInfo{
	Version: version,
	GitCommit: gitCommit,
	BuildDate: buildDate,
	GoVersion: runtime.Version(),
	Platform: runtime.GOOS + "/" + runtime.GOARCH,
}