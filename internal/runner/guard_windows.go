package runner

import (
	"context"
	"errors"
	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"net"
	"runtime"
	"strings"
)

func firewallObject(class string) (*ole.IDispatch, error) {
	obj, err := oleutil.CreateObject(class)
	if err != nil {
		return nil, err
	}
	defer obj.Release()
	return obj.QueryInterface(ole.IID_IDispatch)
}

// FR-023: restrict selected IPv6 destinations on non-tunnel adapters.
func Guard(ctx context.Context, id, iface string, prefixes []string, enable bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		var hr *ole.OleError
		if !errors.As(err, &hr) || hr.Code() != 1 {
			return err
		}
	}
	defer ole.CoUninitialize()
	policy, err := firewallObject("HNetCfg.FwPolicy2")
	if err != nil {
		return err
	}
	defer policy.Release()
	collection, err := oleutil.GetProperty(policy, "Rules")
	if err != nil {
		return err
	}
	defer collection.Clear()
	name := "wgshift-guard-" + id
	if !enable {
		v, err := oleutil.CallMethod(collection.ToIDispatch(), "Remove", name)
		if v != nil {
			v.Clear()
		}
		return err
	}
	for _, profile := range []int32{1, 2, 4} {
		v, err := oleutil.GetProperty(policy, "FirewallEnabled", profile)
		if err != nil {
			return err
		}
		enabled := v.Val != 0
		v.Clear()
		if !enabled {
			return errors.New("Windows firewall must be enabled for all profiles")
		}
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return err
	}
	var names []string
	for _, i := range interfaces {
		if i.Flags&net.FlagLoopback == 0 && !strings.EqualFold(iface, i.Name) {
			names = append(names, i.Name)
		}
	}
	if len(names) == 0 {
		return errors.New("no other network interfaces")
	}
	rule, err := firewallObject("HNetCfg.FWRule")
	if err != nil {
		return err
	}
	defer rule.Release()
	for _, p := range []struct {
		name  string
		value any
	}{
		{"Name", name}, {"Direction", int32(2)}, {"Action", int32(0)}, {"RemoteAddresses", strings.Join(prefixes, ",")}, {"Interfaces", names}, {"Enabled", true},
	} {
		v, err := oleutil.PutProperty(rule, p.name, p.value)
		if err != nil {
			return err
		}
		v.Clear()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	v, err := oleutil.CallMethod(collection.ToIDispatch(), "Add", rule)
	if v != nil {
		v.Clear()
	}
	return err
}

// The firewall policy targets other adapters and survives tunnel recreation.
func ReattachGuard(id, iface string) error { return nil }
