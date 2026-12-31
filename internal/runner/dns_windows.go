package runner

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"runtime"
	"slices"
	"unsafe"

	"wgshift/internal/dnsproxy"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func checkDNSManager() error { return nil }

// FR-012 / T-131: adapters without IPv6 DNS can advertise these Windows
// placeholders. Trying all three consumes the proxy timeout before the
// first real resolver. Only filter addresses discovered through Windows.
func appendSystemDNS(servers []netip.Addr, ip netip.Addr) []netip.Addr {
	ip = ip.Unmap()
	switch ip.String() {
	case "fec0:0:0:ffff::1", "fec0:0:0:ffff::2", "fec0:0:0:ffff::3":
		return servers
	}
	if slices.Contains(servers, ip) {
		return servers
	}
	return append(servers, ip)
}

func systemDNS() ([]netip.Addr, error) {
	size := uint32(15000)
	for {
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, 0, 0, first, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err != nil {
			return nil, err
		}
		var servers []netip.Addr
		for a := first; a != nil; a = a.Next {
			if a.OperStatus != windows.IfOperStatusUp {
				continue
			}
			for s := a.FirstDnsServerAddress; s != nil; s = s.Next {
				if ip, ok := netip.AddrFromSlice(s.Address.IP()); ok {
					servers = appendSystemDNS(servers, ip)
				}
			}
		}
		return servers, nil
	}
}

// FR-012: call the same WMI provider as Add/Remove-DnsClientNrptRule.
// Exact FQDNs (no leading dot) leave unrelated names on their normal path.
func applyDNS(ctx context.Context, id, iface string, names, search []string, servers []netip.Addr) error {
	if err := nrpt(ctx, "Add", map[string]any{"Namespace": names, "NameServers": []string{dnsproxy.Loopback}, "DisplayName": id}); err != nil {
		return err
	}
	owned, err := dnsRuleNames(id)
	if err != nil {
		return err
	}
	if len(owned) == 0 {
		return errors.New("Windows did not install the requested DNS policy")
	}
	return nil
}

func (NetshRunner) RemoveDNS(ctx context.Context, id, iface string) error {
	names, err := dnsRuleNames(id)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := nrpt(ctx, "Remove", map[string]any{"Name": name, "Force": true}); err != nil {
			return err
		}
	}
	if len(names) > 0 {
		remaining, err := dnsRuleNames(id)
		if err != nil {
			return err
		}
		if len(remaining) != 0 {
			return errors.New("Windows DNS policy still present")
		}
	}
	return nil
}

// Look up the provider-generated rule ID by our random write-ahead token.
// The registry is read-only; only the DNS provider updates the resolver.
func dnsRuleNames(id string) ([]string, error) {
	root, err := registry.OpenKey(registry.LOCAL_MACHINE, "SYSTEM\\CurrentControlSet\\Services\\Dnscache\\Parameters\\DnsPolicyConfig", registry.READ)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	keys, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, k := range keys {
		rule, err := registry.OpenKey(root, k, registry.QUERY_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		display, _, err := rule.GetStringValue("DisplayName")
		rule.Close()
		if err != nil && !errors.Is(err, registry.ErrNotExist) {
			return nil, err
		}
		if display == id {
			found = append(found, k)
		}
	}
	return found, nil
}

func nrpt(ctx context.Context, method string, params map[string]any) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		var hr *ole.OleError
		if !errors.As(err, &hr) || hr.Code() != 1 {
			return err
		}
	}
	defer ole.CoUninitialize()
	loc, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		return err
	}
	defer loc.Release()
	dispatch, err := loc.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer dispatch.Release()
	const class = "PS_DnsClientNrptRule"
	service, err := oleutil.CallMethod(dispatch, "ConnectServer", ".", "root\\Microsoft\\Windows\\DNS")
	if err != nil {
		return err
	}
	defer service.Clear()
	obj, err := oleutil.CallMethod(service.ToIDispatch(), "Get", class)
	if err != nil {
		return err
	}
	defer obj.Clear()
	methods, err := oleutil.GetProperty(obj.ToIDispatch(), "Methods_")
	if err != nil {
		return err
	}
	defer methods.Clear()
	op, err := oleutil.CallMethod(methods.ToIDispatch(), "Item", method)
	if err != nil {
		return err
	}
	defer op.Clear()
	schema, err := oleutil.GetProperty(op.ToIDispatch(), "InParameters")
	if err != nil {
		return err
	}
	defer schema.Clear()
	input, err := oleutil.CallMethod(schema.ToIDispatch(), "SpawnInstance_")
	if err != nil {
		return err
	}
	defer input.Clear()
	for field, value := range params {
		v, err := oleutil.PutProperty(input.ToIDispatch(), field, value)
		if err != nil {
			return fmt.Errorf("set DNS policy %s: %w", field, err)
		}
		v.Clear()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	result, err := oleutil.CallMethod(service.ToIDispatch(), "ExecMethod", class, method, input.ToIDispatch())
	if err != nil {
		return fmt.Errorf("DNS policy %s: %w", method, err)
	}
	defer result.Clear()
	// Some versions of this provider return VT_EMPTY on success without
	// PassThru. Both callers verify the actual policy change independently.
	if result.ToIDispatch() == nil {
		return nil
	}
	code, err := oleutil.GetProperty(result.ToIDispatch(), "ReturnValue")
	if err != nil {
		return err
	}
	defer code.Clear()
	if code.Val != 0 {
		return fmt.Errorf("DNS policy %s failed (%d)", method, code.Val)
	}
	return nil
}
