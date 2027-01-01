package daemon

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"time"

	"wgshift/internal/state"
)

const defaultControlPollInterval = 250 * time.Millisecond

type controlResult struct {
	req  state.ControlMessage
	addr string
	err  error
}

// controlClaimPath is the private name used to atomically claim request.json
// so one request is processed once and a newly written request is not lost.
func controlClaimPath(dataDir string) string {
	return state.ControlRequestPath(dataDir) + ".processing"
}

func (d *Daemon) cleanupControl() error {
	if err := state.CleanupControl(d.controlReqPath, d.controlRespPath); err != nil {
		return err
	}
	if err := os.Remove(d.controlClaimPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// claimControlRequest moves request.json aside, reads and validates it, and
// removes the claimed file. Malformed or oversized requests are rejected and
// deleted (E-05) and reported with found=true and a non-nil error.
func (d *Daemon) claimControlRequest() (req state.ControlMessage, found bool, err error) {
	if err := os.Rename(d.controlReqPath, d.controlClaimPath); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return state.ControlMessage{}, false, nil
		}
		// Windows may refuse to replace an existing claim left by a crash.
		if rmErr := os.Remove(d.controlClaimPath); rmErr != nil && !errors.Is(rmErr, fs.ErrNotExist) {
			return state.ControlMessage{}, false, err
		}
		if err := os.Rename(d.controlReqPath, d.controlClaimPath); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return state.ControlMessage{}, false, nil
			}
			return state.ControlMessage{}, false, err
		}
	}
	defer os.Remove(d.controlClaimPath)
	req, err = state.ReadControlRequest(d.controlClaimPath)
	if err != nil {
		return state.ControlMessage{}, true, err
	}
	return req, true, nil
}

func (d *Daemon) pollControl(ctx context.Context, done chan controlResult, busy bool) (chan controlResult, bool, *state.ControlMessage) {
	req, found, err := d.claimControlRequest()
	if err != nil || !found {
		return done, busy, nil
	}
	if req.Action == state.ActionStop {
		return done, busy, &req
	}
	if busy {
		d.writeControlFailure(req, CodeRotateInProgress)
		return done, busy, nil
	}
	_ = os.Remove(d.controlRespPath)
	// FR-029: run on the control loop so a timer or health check cannot
	// observe partially applied settings. Domain workers use the same mutex.
	if req.Action == state.ActionRoutes {
		d.writeControlResult(controlResult{req: req, err: d.writeRoutes(req.ID)})
		return done, false, nil
	}
	if req.Action == state.ActionRules {
		d.writeControlResult(controlResult{req: req, err: d.applyLiveRules(ctx, req.ID)})
		return done, false, nil
	}
	ch := make(chan controlResult, 1)
	go func() {
		if req.Action == state.ActionLookup {
			ch <- controlResult{req: req, err: d.inspectDNS(ctx, req.ID)}
			return
		}
		addr, err := d.rotate(ctx, state.RotationManual)
		ch <- controlResult{req: req, addr: addr, err: err}
	}()
	return ch, true, nil
}

func (d *Daemon) writeControlResult(res controlResult) {
	if res.err != nil {
		code := ErrorCode(res.err)
		if code == "" {
			code = CodeCleanupFailed
		}
		d.writeControlFailure(res.req, code)
		return
	}
	resp, err := state.NewControlResponse(res.req, true, res.addr, "", d.now())
	if err != nil {
		return
	}
	_ = writeControlResponseRetry(d.controlRespPath, resp)
}

func (d *Daemon) writeControlFailure(req state.ControlMessage, code string) {
	resp, err := state.NewControlResponse(req, false, "", code, d.now())
	if err != nil {
		return
	}
	_ = os.Remove(d.controlRespPath)
	_ = writeControlResponseRetry(d.controlRespPath, resp)
}

// writeStopResult reports the outcome of a stop request after Stop has already
// cleaned the control directory (FR-015).
func (d *Daemon) writeStopResult(req state.ControlMessage, stopErr error) {
	if stopErr != nil {
		code := ErrorCode(stopErr)
		if code == "" {
			code = CodeCleanupFailed
		}
		d.writeControlFailure(req, code)
		return
	}
	resp, err := state.NewControlResponse(req, true, "", "", d.now())
	if err != nil {
		return
	}
	_ = os.Remove(d.controlRespPath)
	_ = writeControlResponseRetry(d.controlRespPath, resp)
}

// writeControlResponseRetry retries transient Windows sharing violations when
// a polling client or scanner briefly holds the destination/temp file.
func writeControlResponseRetry(path string, resp state.ControlMessage) error {
	var err error
	for i := 0; i < 100; i++ {
		if err = state.WriteControlResponse(path, resp); err == nil {
			return nil
		}
		time.Sleep(5 * time.Millisecond)
	}
	return err
}

func (d *Daemon) rejectShuttingDown() {
	req, found, err := d.claimControlRequest()
	if err != nil || !found {
		return
	}
	d.writeControlFailure(req, CodeShuttingDown)
}
