package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/daemon"
	"wgshift/internal/pool"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

type transfer struct {
	pid    int
	at     time.Time
	rx, tx int64
}

func byteRate(prev, cur int64, elapsed time.Duration) string {
	if cur < prev || elapsed <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f B/s", float64(cur-prev)/elapsed.Seconds())
}

// FR-030. Read telemetry only. Exiting this loop never stops the daemon.
func watchCommand(c commandContext, cfg config.Config, args []string) int {
	fs := flag.NewFlagSet("watch", flag.ContinueOnError)
	once := fs.Bool("once", false, "")
	delay := fs.Duration("interval", 2*time.Second, "")
	if parseFlags(fs, args) != nil || *delay < time.Second {
		return writeCLIError(c.stderr, config.CodeInvalidConfig, "expected watch [--once] [--interval 2s]", "use an interval of at least 1s")
	}
	ctx, cancel := c.opts.signalContext(context.Background(), os.Interrupt)
	defer cancel()
	style := c.opts.stdoutStyle(c.stdout)
	live := style.tty && !*once
	if live && style.color {
		fmt.Fprint(c.stdout, "\x1b[?1049h")
		defer fmt.Fprint(c.stdout, "\x1b[?1049l")
	}
	ticker := time.NewTicker(*delay)
	defer ticker.Stop()
	var prev transfer
	for {
		rows, sample, err := watchRows(c, cfg, prev)
		if err != nil {
			return renderReadError(c.stderr, err, "session")
		}
		if live && style.color {
			fmt.Fprint(c.stdout, "\x1b[H\x1b[J")
		}
		fmt.Fprintln(c.stdout, style.Paint(TokenPrimary, "wgshift watch"), c.opts.now().Format("2006-01-02 15:04:05 MST"))
		if WriteSummary(c.stdout, rows) != nil {
			return 1
		}
		if !live {
			return 0
		}
		fmt.Fprintln(c.stdout, "Ctrl+C to exit watch")
		prev = sample
		select {
		case <-ctx.Done():
			return 0
		case <-ticker.C:
		}
		cfg, err = config.Load(c.configPath())
		if err != nil {
			return renderReadError(c.stderr, err, "config")
		}
	}
}

func watchRows(c commandContext, cfg config.Config, prev transfer) ([]SummaryRow, transfer, error) {
	now := c.opts.now()
	var sample transfer
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return nil, sample, err
	}
	ps, err := state.LoadPoolStateFor(c.statePath(), p)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, sample, err
	}
	held, err := state.NewLock(state.LockPath(c.dataDir)).Held()
	if err != nil {
		return nil, sample, err
	}
	sess, err := state.LoadRunSession(state.SessionPath(c.dataDir))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, sample, err
	}
	status, active, handshake, rx, tx, down, up := "stopped", "-", "-", "-", "-", "-", "-"
	if err == nil {
		status = "recovery_needed"
	}
	if held {
		status = "starting"
	}
	if held && err == nil {
		status = string(sess.State)
		active = derefAddress(sess.ActiveAddress)
		if peers, e := runner.TunnelPeers(sess.OwnedTunnel); e == nil && len(peers) > 0 {
			sample = transfer{pid: sess.PID, at: now}
			var last time.Time
			for _, peer := range peers {
				sample.rx += peer.Received
				sample.tx += peer.Sent
				if peer.Handshake.After(last) {
					last = peer.Handshake
				}
			}
			handshake = "none yet"
			if !last.IsZero() {
				handshake = last.In(now.Location()).Format("2006-01-02 15:04:05")
			}
			rx, tx = fmt.Sprintf("%d B", sample.rx), fmt.Sprintf("%d B", sample.tx)
			if sample.pid == prev.pid {
				down = byteRate(prev.rx, sample.rx, now.Sub(prev.at))
				up = byteRate(prev.tx, sample.tx, now.Sub(prev.at))
			}
		}
	}
	next := func(clock string) string {
		if clock == "" {
			return "off"
		}
		return now.Add(daemon.NextDaily(now, clock)).Format("2006-01-02 15:04 MST")
	}
	interval := "off"
	if cfg.IntervalSeconds > 0 && held && err == nil {
		at, e := time.Parse(time.RFC3339, sess.LastRotationAt)
		if e == nil {
			interval = at.Add(time.Duration(cfg.IntervalSeconds) * time.Second).In(now.Location()).Format("2006-01-02 15:04:05")
		}
	}
	return []SummaryRow{{"profile", c.profile}, {"state", status}, {"interface", cfg.Interface}, {"active", active}, {"pool used", fmt.Sprintf("%d/%d", ps.NextIndex, p.Size())}, {"handshake", handshake}, {"received", rx}, {"sent", tx}, {"download", down}, {"upload", up}, {"next interval", interval}, {"daily rotation", next(cfg.Features.Schedule)}, {"daily reset", next(cfg.Features.ResetSchedule)}}, sample, nil
}
