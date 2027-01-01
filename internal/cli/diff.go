package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"wgshift/internal/config"
)

// FR-036. Compare credential-bearing fields separately so even when one
// side is empty neither its value nor the raw WireGuard text is rendered.
func profileFields(cfg config.Config) map[string]string {
	cfg.WireGuardConfig = ""
	cfg.Features.DoH = ""
	cfg.Features.Probe = ""
	cfg.UpdatedAt = ""
	fields := make(map[string]string)
	add := func(v any) {
		data, _ := json.Marshal(v)
		var values map[string]json.RawMessage
		_ = json.Unmarshal(data, &values)
		for k, v := range values {
			if k != "features" {
				fields[k] = string(v)
			}
		}
	}
	add(cfg)
	add(cfg.Features)
	return fields
}
func configDiff(args []string, c commandContext) int {
	if !c.opts.isAdmin() {
		return permissionDenied(c.stderr)
	}
	if len(args) != 2 || !config.ValidProfileName(args[0]) || !config.ValidProfileName(args[1]) {
		return writeCLIError(c.stderr, config.CodeInvalidConfig, "expected two profile names", "see wgshift config diff --help")
	}
	var profiles [2]config.Config
	for i, name := range args {
		cfg, err := config.Load(config.ConfigPath(config.ProfileDataDir(c.baseDir, name)))
		if err != nil {
			return renderCommandError(c.stderr, err, "choose two configured profiles")
		}
		profiles[i] = cfg
	}
	a, b := profiles[0], profiles[1]
	left, right := profileFields(a), profileFields(b)
	keys := slices.Sorted(maps.Keys(left))
	for key := range right {
		if _, ok := left[key]; !ok {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	fmt.Fprintf(c.stdout, "- %s\n+ %s\n", args[0], args[1])
	changed := false
	for _, key := range keys {
		if left[key] == right[key] {
			continue
		}
		changed = true
		fmt.Fprintln(c.stdout, key)
		fmt.Fprintln(c.stdout, "  -", valueOrDefault(left[key]))
		fmt.Fprintln(c.stdout, "  +", valueOrDefault(right[key]))
	}
	for _, pair := range [][3]string{{"WireGuard", a.WireGuardConfig, b.WireGuardConfig}, {"DoH", a.Features.DoH, b.Features.DoH}, {"probe", a.Features.Probe, b.Features.Probe}} {
		if pair[1] != pair[2] {
			changed = true
			fmt.Fprintln(c.stdout, pair[0], "changed (hidden)")
		}
	}
	if !changed {
		fmt.Fprintln(c.stdout, "No configuration differences.")
	}
	return 0
}
func valueOrDefault(v string) string {
	if v == "" {
		return "(default)"
	}
	return v
}
