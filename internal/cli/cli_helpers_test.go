package cli

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

func invokeWithOpts(args []string, opts runOptions) cliRun {
	var stdout, stderr bytes.Buffer
	code := runWith(args, &stdout, &stderr, opts)
	return cliRun{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func baseConfig(routes ...config.RouteConfig) config.Config {
	if routes == nil {
		routes = []config.RouteConfig{}
	}
	return config.Config{
		Version:           config.ConfigVersion,
		Prefix:            "2001:db8:abcd:1200::/60",
		LoopbackPrefixLen: 64,
		Interface:         "wg0",
		IntervalSeconds:   600,
		Routes:            routes,
		UpdatedAt:         "2026-12-29T00:00:00Z",
	}
}

func saveConfig(t *testing.T, dir string, cfg config.Config) {
	t.Helper()
	if err := config.Save(config.ConfigPath(dir), cfg); err != nil {
		t.Fatalf("config.Save: %v", err)
	}
}

func selectProfile(t *testing.T, dir, name string) {
	t.Helper()
	if err := config.SaveSelectedProfile(dir, name); err != nil {
		t.Fatalf("SaveSelectedProfile: %v", err)
	}
}

func poolFor(t *testing.T, cfg config.Config) pool.Pool {
	t.Helper()
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		t.Fatalf("pool.New: %v", err)
	}
	return p
}

func savePoolState(t *testing.T, dir string, cfg config.Config, next uint64, active string) state.PoolState {
	t.Helper()
	p := poolFor(t, cfg)
	ps := state.NewPoolState(p.Fingerprint(), cliTime)
	ps.NextIndex = next
	if active != "" {
		a := active
		ps.ActiveAddress = &a
	}
	if err := state.SavePoolState(state.StatePath(dir), ps); err != nil {
		t.Fatalf("state.SavePoolState: %v", err)
	}
	return ps
}

func saveSession(t *testing.T, dir string, sess state.RunSession) {
	t.Helper()
	if sess.OwnedRoutes == nil {
		sess.OwnedRoutes = []state.OwnedRoute{}
	}
	if err := state.SaveRunSession(state.SessionPath(dir), sess); err != nil {
		t.Fatalf("state.SaveRunSession: %v", err)
	}
}

func newTestSession(t *testing.T, pid int, active string, routes ...state.OwnedRoute) state.RunSession {
	t.Helper()
	sess := state.NewRunSession(pid, cliTime)
	if err := sess.Transition(state.SessionRunning); err != nil {
		t.Fatalf("session.Transition: %v", err)
	}
	if active != "" {
		if err := sess.SetActiveAddress(active); err != nil {
			t.Fatalf("session.SetActiveAddress: %v", err)
		}
	}
	if routes != nil {
		sess.OwnedRoutes = append([]state.OwnedRoute(nil), routes...)
	}
	return sess
}

func acquireLock(t *testing.T, dir string) *state.Lock {
	t.Helper()
	l := state.NewLock(state.LockPath(dir))
	if err := l.Acquire(); err != nil {
		t.Fatalf("lock.Acquire: %v", err)
	}
	t.Cleanup(func() { _ = l.Release() })
	return l
}

func snapshotTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		key := filepath.ToSlash(rel)
		if d.IsDir() {
			out[key] = "dir"
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			// Held lock files cannot be read on Windows; track metadata only.
			out[key] = fmt.Sprintf("unreadable:%d|%d", info.Size(), info.ModTime().UnixNano())
			return nil
		}
		out[key] = fmt.Sprintf("%x|%d", data, info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		t.Fatalf("snapshotTree(%s): %v", root, err)
	}
	return out
}

func assertTreeUnchanged(t *testing.T, root string, before map[string]string) {
	t.Helper()
	after := snapshotTree(t, root)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("data directory changed:\nbefore: %v\nafter:  %v", before, after)
	}
}

func fixedNow() time.Time { return cliTime }
