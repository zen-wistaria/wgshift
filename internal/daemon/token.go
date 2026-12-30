package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"math/bits"
	"os/exec"
	"strings"
	"time"

	"wgshift/internal/state"
)

// defaultTokenPollInterval is how often FR-013 checks today's OpenCode usage.
const defaultTokenPollInterval = 30 * time.Second

type tokenResult struct {
	usage uint64
	err   error
}

func (d *Daemon) poolExhausted() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return !d.cfg.Features.Recycle && d.poolState.NextIndex >= d.pool.Size()
}

// setTokenProgress persists the token day/tier in PoolState so a later start
// catches up on multiples crossed while no session was running (FR-013 AC3).
func (d *Daemon) setTokenProgress(day string, tier uint64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.poolState.TokenDay == day && d.poolState.TokenTier != nil && *d.poolState.TokenTier == tier {
		return nil
	}
	updated := d.poolState
	updated.TokenDay = day
	updated.TokenTier = &tier
	updated.UpdatedAt = state.FormatTime(d.now())
	if err := state.SavePoolState(d.statePath, updated); err != nil {
		return err
	}
	d.poolState = updated
	return nil
}

// openCodeTokenUsage returns today's OpenCode token total using the exact
// integer JSON output (FR-013). No shell is involved.
func openCodeTokenUsage(ctx context.Context) (uint64, error) {
	cmd := exec.CommandContext(ctx, "opencode", "stats", "--days", "1", "--json")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if stderr := strings.TrimSpace(string(exitErr.Stderr)); stderr != "" {
				return 0, fmt.Errorf("opencode stats: %w: %s", err, stderr)
			}
		}
		return 0, fmt.Errorf("opencode stats: %w", err)
	}
	return parseOpenCodeTokenUsage(out)
}

type openCodeStats struct {
	Tokens openCodeTokens `json:"tokens"`
}

type openCodeTokens struct {
	Input     uint64 `json:"input"`
	Output    uint64 `json:"output"`
	Reasoning uint64 `json:"reasoning"`
	Cache     struct {
		Read  uint64 `json:"read"`
		Write uint64 `json:"write"`
	} `json:"cache"`
}

// parseOpenCodeTokenUsage sums all token counters exactly; display rounding
// from "m"/"b" text output is never used (FR-013).
func parseOpenCodeTokenUsage(data []byte) (uint64, error) {
	var stats openCodeStats
	if err := json.Unmarshal(data, &stats); err != nil {
		return 0, fmt.Errorf("parse opencode stats: %w", err)
	}
	var total uint64
	for _, n := range []uint64{
		stats.Tokens.Input,
		stats.Tokens.Output,
		stats.Tokens.Reasoning,
		stats.Tokens.Cache.Read,
		stats.Tokens.Cache.Write,
	} {
		var carry uint64
		total, carry = bits.Add64(total, n, 0)
		if carry != 0 {
			return 0, fmt.Errorf("parse opencode stats: token total overflows uint64")
		}
	}
	return total, nil
}
