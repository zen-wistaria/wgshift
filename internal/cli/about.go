package cli

import (
	"fmt"
	"io"
)

// aboutCommand prints project metadata: version, author, license (API-15).
func aboutCommand(stdout io.Writer) int {
	if _, err := fmt.Fprintln(stdout, "wgshift"); err != nil {
		return 1
	}
	rows := []SummaryRow{
		{Label: "version", Value: Version},
		{Label: "author", Value: Author},
		{Label: "license", Value: License},
		{Label: "description", Value: "IPv6 prefix rotation for WireGuard"},
	}
	if err := WriteSummary(stdout, rows); err != nil {
		return 1
	}
	return 0
}
