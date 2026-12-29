//go:build !windows

package runner

func hostsFilePath() string {
	return "/etc/hosts"
}
