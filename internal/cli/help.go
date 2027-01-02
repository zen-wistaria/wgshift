package cli

import (
	"fmt"
	"io"
	"runtime"
	"strings"
)

// API-10, FR-014: use the same help paths for dispatch and Windows UAC.
// A bare "help" is special only at a command boundary, never as a flag value.
func helpRequest(args []string) (string, bool) {
	if len(args) == 0 {
		return "", true
	}
	for i, arg := range args {
		switch arg {
		case "help", "-h", "--help":
			if i == 0 {
				if arg == "help" && len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
					return "help", true
				}
				return strings.Join(args[1:], " "), true
			}
			path := args[:i]
			for j, part := range path {
				if strings.HasPrefix(part, "-") {
					if arg == "help" {
						return "", false
					}
					path = path[:j]
					break
				}
			}
			return strings.Join(path, " "), true
		}
	}
	return "", false
}

type helpPage struct {
	name, args, summary, details string
}

func writeHelp(stdout, stderr io.Writer, topic string, style Style) int {
	if topic == "" || topic == "all" {
		writeSections(stdout, style, usageText)
		if topic == "all" {
			for _, page := range helpPages {
				fmt.Fprintln(stdout)
				page.write(stdout, style)
			}
		}
		return 0
	}
	for _, page := range helpPages {
		if page.name == topic {
			page.write(stdout, style)
			return 0
		}
	}
	return writeCLIError(stderr, "unknown_command", fmt.Sprintf("unknown help topic %q", topic), `run "wgshift help" for the command list`)
}

// Color section headings only. Indentation carries the same structure in pipes.
func writeSections(w io.Writer, style Style, text string) {
	for line := range strings.SplitSeq(strings.TrimSuffix(text, "\n"), "\n") {
		if strings.HasSuffix(line, ":") && !strings.HasPrefix(line, " ") {
			line = style.Paint(TokenPrimary, line)
		}
		fmt.Fprintln(w, line)
	}
}

func (p helpPage) write(w io.Writer, style Style) {
	fmt.Fprintln(w, style.Paint(TokenPrimary, "wgshift "+p.name))
	fmt.Fprintf(w, "  %s\n\nUsage:\n  wgshift %s", p.summary, p.name)
	if p.args != "" {
		fmt.Fprint(w, " ", p.args)
	}
	fmt.Fprintln(w)
	if p.details != "" {
		fmt.Fprintln(w)
		writeSections(w, style, p.details)
	}
}

const usageText = `wgshift - Manage WireGuard tunnels and rotate IPv6 addresses.
Usage: wgshift <command> [options]

Profiles and routing:
  config       Manage profiles, rotation, DNS, routes and recovery.
  route        Check IPv6 paths and list live domain routes.
  dns          Compare upstream DNS with local proxy answers.

Session:
  start        Start the tunnel and background session.
  status       Show the active IPv6 address, peers and routes.
  rotate       Switch to a random unused subnet.
  stop         Stop the session and bring down the tunnel.
  watch        Monitor the selected profile and traffic rates.
  doctor       Check tunnel health, DNS and public IPv6 connectivity.

Address pool:
  pool         Inspect usage and excluded subnets.
  history      Show recent allocations, newest first.
  reset        Clear pool usage after confirmation.

System and files:
  autostart    Enable or disable startup at boot.
  shell        Open an interactive prompt with Tab and command history.
  tray         Open the Windows notification area icon.
  backup       Save a private copy of the profile and pool state.
  restore      Import a backup as a new profile.
  update       Check for updates or upgrade this installation.
  version      Print the installed version.
  about        Show version, author and license.
  help         Show a command guide. Use "help all" for every command.

Global options:
  --data-dir <path>   Override the data directory.
  -h, --help          Show help without administrator access.
`

func setupExample() string {
	shell, continuation := "Bash", "\\"
	if runtime.GOOS == "windows" {
		shell, continuation = "PowerShell", "`"
	}
	return fmt.Sprintf("  New profile (%s)\n    wgshift config set --profile work --wg-config wg0.conf %s\n      --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64", shell, continuation)
}

const featureGuide = `DNS and routing:
  --domains <names>       Replace the list of domains routed over WireGuard.
                          Refresh IPv6 routes at the AAAA or CNAME TTL.
  --protect <prefixes>    Restrict these IPv6 prefixes to the tunnel.
  --cache                 Cache DNS replies locally for up to 5 minutes.
  --doh <url>             Use DNS over HTTPS with an IP literal in the URL.

Separate entries with commas. AAAA lookups retry in the background.
*.example.com covers subdomains only. The proxy learns them on AAAA queries.
Allow the destinations in the peer's AllowedIPs. Limit: 64 session routes.

Rotation:
  --blacklist <entries>   Replace excluded IPv6 addresses or subnets.
  --schedule <HH:MM>      Rotate daily at this local time.
  --reset-schedule HH:MM  Reset pool usage daily at this local time.
                          Keep the active IP and free the other subnets.
  --recycle               Reuse subnets only after the pool is exhausted.
  --recycle-after <time>  Minimum time since the last allocation, e.g. 24h.
                          Requires --recycle to take effect.

Health and recovery:
  --health <seconds>      Check every 10 to 86400 seconds. Use 0 to disable.
  --probe <url>           Check public IPv6 via an HTTPS endpoint.
  --reconnect             Reconnect after failed checks. Requires --health.
  --rotate-failure        Rotate after failures. Requires --health and --probe.

Domain lists apply live. Other options take effect on the next start.
Use =false for switches. See
"wgshift config unset --help" to restore defaults. Setting a list replaces
all its entries. Use add or remove to update individual rules.

Examples:
  wgshift config set --domains "example.com,*.example.com"
  wgshift config domain remove --host "*.example.com"
  wgshift config domain clear
  wgshift config protect remove --dst 2001:db8:5::/48
  wgshift config blacklist remove --ip 2001:db8::1
  wgshift config set --health 60 --reconnect
  wgshift config unset health`

// Keep the full reference in the same order as the command index.
var helpPages = []helpPage{
	{"config", "<subcommand> [flags]", "Manage the selected profile. Route and DNS rules apply live.", `Subcommands:
  set [flags]      Create a profile or change only the supplied options.
  show             Inspect the active profile's saved settings.
  unset <keys>     Restore optional settings to their defaults.
  diff <a> <b>     Compare two profiles without showing credentials.
  profiles         Create, copy, rename, remove or list profiles.
  use [name]       Select a profile or show the current selection.

Rules (add, remove, list, clear):
  domain           Route IPv6 by domain or wildcard, following DNS TTLs.
  route            Route fixed IPv6 prefixes.
  protect          Restrict IPv6 prefixes to the tunnel.
  block            Filter IPv4 DNS answers for selected names.
  map              Assign IPv4 or IPv6 addresses to exact names.
  blacklist        Exclude IPv6 addresses or subnets from rotation.

Route, domain, block and map edits apply without restarting the tunnel.

Examples:
  wgshift config set --help
  wgshift config set --schedule 02:30
  wgshift config unset schedule
  wgshift config domain add --host "*.example.com"
  wgshift config domain remove --host "*.example.com"

The clear action removes the entire selected list without confirmation.
Use "wgshift config <subcommand> --help" for options and examples.`},
	{"config unset", "<key> [key ...]", "Restore optional settings to their defaults in one update.", `Keys:
  Rotation   interval, auto-rotate-tokens, token-threshold, schedule,
             reset-schedule, recycle, recycle-after, blacklist
  Recovery   health, reconnect, probe, rotate-failure
  DNS        domains, protect, cache, doh

Use spaces between keys. Clearing health also disables reconnect and
rotate-failure. Clearing probe disables rotate-failure. Clearing the token
threshold disables token rotation. Clearing a list removes all its entries.

Examples:
  wgshift config unset schedule
  wgshift config unset health probe
  wgshift config unset domains protect cache doh
  wgshift config unset recycle recycle-after`},
	{"config set", "[flags]", "Create or update a profile and select it as the default.", `First setup:
  --profile <name>           Required if no profile is selected. Use up to 32
                             lowercase letters, digits, hyphens or underscores.
                             Stop the current session before switching profiles.
  --wg-config <file.conf>    Import one WireGuard file. Its filename sets the
                             interface. The private key is saved in config.json.
                             IPv6 DNS servers get /128 routes on import.
  --prefix <ipv6/prefix>     IPv6 block routed to this host.
  --loopback-prefix <len>    Subnet length, longer than the pool prefix.
                             A /60 pool with /64 subnets gives 16 choices.
  --interface <name>         Prepare a profile without importing a file yet.
                             Import a .conf before starting the tunnel.

Automatic rotation:
  --interval <duration>       Time-based rotation interval, e.g. 10m or 1h.
                              Default is 0 (off).
  --auto-rotate-tokens[=bool] Rotate at daily OpenCode token thresholds.
  --token-threshold <N>m      Millions of tokens per rotation, e.g. 15m.

Edit --domains on its own while running. Stop before importing WireGuard.
Later calls change only supplied options.
Named profiles live in <data-dir>/profiles/<name>. The profile named
"default" uses <data-dir> itself. All commands use the selected profile.

Examples:
` + setupExample() + `

  Change an existing profile
    wgshift config set --interval 10m
    wgshift config set --auto-rotate-tokens --token-threshold 15m

` + featureGuide},
	{"config diff", "<first> <second>", "Compare two configured profiles without changing the selection.", `Minus lines show the first profile. Plus lines show the second.
WireGuard data and private URLs are hidden. Pool state is not compared.

Example:
  wgshift config diff work lab`},
	{"config show", "", "Show the saved profile.", `For live tunnel details, run "wgshift status".`},
	{"config profiles", "[subcommand]", "Manage profiles. DEFAULT=yes marks the selected profile.", `Subcommands:
  add <name>      Create and select an empty profile.
  rename <a> <b>  Change the name of a stopped profile.
  clone <a> <b>   Copy a stopped profile, including its pool state.
  remove <name>   Delete a stopped profile and its local data.
  list            List all profiles. This is the default action.

Select another profile with "wgshift config use <name>".`},
	{"config profiles add", "<name>", "Create and select an empty profile.", `Stop the selected profile first. Finish setup with config set.
Use 1-32 lowercase letters, digits, underscores or hyphens.
Start with a letter or digit. Existing profiles are never overwritten.

Example at the wgshift> prompt:
  config profiles add work
  config set --prefix 2001:db8::/60 --loopback-prefix 64 --wg-config wg0.conf

You can also create and configure a profile with config set --profile.`},
	{"config profiles rename", "<old> <new>", "Rename a stopped profile and keep its pool, logs and selection.", `Disable autostart first. The root profile "default" has a fixed name.
You can rename the profile back. A leftover WireGuard log is preserved
under previous-<id> in the target. Other existing files block the rename.

Example:
  wgshift config profiles rename work office`},
	{"config profiles clone", "<source> <new>", "Copy a stopped profile, its WireGuard keys and pool state.", `The new profile is not selected. Logs and autostart are not copied.
Do not run both copies at once. They share a WireGuard identity.

Example:
  wgshift config profiles clone work lab`},
	{"config profiles remove", "<name>", "Delete a stopped profile, including its keys, pool state and log.", `Stop the profile and disable its autostart service first.
This command does not ask for confirmation. Backups are kept.

Example:
  wgshift config profiles remove work`},
	{"config profiles list", "", "List profiles and their configuration status.", `DEFAULT=yes marks the selected profile. CONFIG=pending means the profile
needs its first config set. Use "wgshift config use <name>" to select it.`},
	{"config use", "[name]", "Select a saved profile or show the current selection.", `Run "wgshift stop" before switching profiles. Omit the name to view the
current selection without stopping the session.

Examples:
  wgshift config use work
  wgshift config use`},
	{"config domain", "<subcommand>", "Route IPv6 traffic over WireGuard using AAAA records.", `Subcommands:
  add --host <names>      Add exact names or wildcard patterns.
  remove --host <names>   Remove only the specified entries.
  list                    Show the saved rules.
  clear                   Remove all domain routes from this profile.

Changes apply live. Use commas for multiple names. *.example.com matches
subdomains only. The DNS proxy learns matching names from AAAA requests.
AAAA lookups retry in the background every 5s on failure or 30s if empty.
Routes follow DNS TTLs. Run "wgshift status" to see active /128 routes.

Examples:
  wgshift config domain add --host "example.com,*.example.com"
  wgshift config domain list
  wgshift config domain remove --host "*.example.com"
  wgshift config domain clear

To replace the entire list, use "wgshift config set --domains <names>".`},
	{"config domain add", "--host <names>", "Append one or more domain rules without replacing existing entries.", `Example:
  wgshift config domain add --host "example.com,*.example.com"`},
	{"config domain remove", "--host <names>", "Delete exact entries from the saved list. Quote wildcard patterns.", `Example:
  wgshift config domain remove --host "*.example.com"

Use "wgshift config domain clear" to remove every domain rule.`},
	{"config domain list", "", "Show saved domain rules. Use status for live IPv6 routes.", ""},
	{"config domain clear", "", "Remove all domain routes. Static routes and DNS mappings are kept.", ""},
	{"config protect", "<subcommand>", "Keep selected IPv6 prefixes on the tunnel during a session.", `Subcommands:
  add --dst <prefixes>      Protect comma-separated IPv6 prefixes.
  remove --dst <prefixes>   Remove the listed prefixes from protection.
  list                      Show protected prefixes.
  clear                     Remove all protected prefixes.

Examples:
  wgshift config protect add --dst 2001:db8:5::/48
  wgshift config protect remove --dst 2001:db8:5::/48`},
	{"config protect add", "--dst <prefixes>", "Protect one or more IPv6 prefixes. Avoid the tunnel endpoint.", `Example:
  wgshift config protect add --dst 2001:db8:5::/48`},
	{"config protect remove", "--dst <prefixes>", "Remove the specified protection rules.", `Example:
  wgshift config protect remove --dst 2001:db8:5::/48`},
	{"config protect list", "", "List protected IPv6 prefixes.", ""},
	{"config protect clear", "", "Remove protection rules for all IPv6 prefixes.", ""},
	{"config blacklist", "<subcommand>", "Exclude IPv6 addresses or subnets from future rotations.", `Subcommands:
  add --ip <IPv6[/prefix]>      Exclude a subnet or an address's subnet.
  remove --ip <IPv6[/prefix]>   Remove a saved exclusion.
  list                          Show exclusions.
  clear                         Remove all exclusions.

Stop the session before editing the list.`},
	{"config blacklist add", "--ip <IPv6[/prefix]>", "Exclude the subnet containing an address or a range of subnets.", `Examples:
  wgshift config blacklist add --ip 2001:db8:abcd:1204::1
  wgshift config blacklist add --ip 2001:db8:abcd:1205::/64`},
	{"config blacklist remove", "--ip <IPv6[/prefix]>", "Remove an exclusion using the exact entry from the list.", `Example:
  wgshift config blacklist remove --ip 2001:db8:abcd:1205::/64`},
	{"config blacklist list", "", "Show excluded IPv6 addresses and prefixes for this profile.", ""},
	{"config blacklist clear", "", "Remove all rotation exclusions without resetting pool usage.", ""},
	{"config route clear", "", "Remove all static routes. Domain and protection rules are kept.", ""},
	{"config block clear", "", "Remove every IPv4 DNS filter. Local mappings are kept.", ""},
	{"config map clear", "", "Remove all local DNS mappings. IPv4 filters are kept.", ""},
	{"config route", "<subcommand> [flags]", "Manage static IPv6 routes. Changes apply to the running session.", `Subcommands:
  add --dst <prefixes>    Add one or more destinations.
  remove --dst <prefix>   Delete a destination from the profile.
  list                    List configured routes.
  clear                   Remove every static route.

Examples:
  wgshift config route add --dst 2001:db8::/48
  wgshift config route add --help

For automatic AAAA routes, see "wgshift config domain --help".`},
	{"config route add", "--dst <ipv6/prefix[,...]> [options]", "Add static routes to the profile's WireGuard interface.", `Options:
  --dst <ipv6/prefix[,...]>  Comma-separated destination IPv6 prefixes.
  --via <ipv6>               Optional next-hop IPv6 gateway address.
  --metric <1..9999>         Route metric. Omit to use the system default.

--dst is required. All destinations share the same gateway and metric.
The gateway flag --via is optional.
You can omit it to route directly via the WireGuard interface.
An invalid or duplicate prefix rejects the entire list.

Examples:
  wgshift config route add --dst 2001:db8::/48
  wgshift config route add --dst 2001:db8::/48,2001:db8:1::/48
  wgshift config route add --dst ::/0 --via fe80::1 --metric 100`},
	{"config route remove", "--dst <ipv6/prefix>", "Remove one static route by destination prefix.", `Example:
  wgshift config route remove --dst 2001:db8::/48`},
	{"config route list", "", "List the persistent routes saved in the profile.", `Run "wgshift status" to include active domain routes.`},
	{"config block", "<subcommand> [flags]", "Filter IPv4 answers live in the local DNS proxy. IPv6 still works.", `Subcommands:
  add --host <names>     Block A records for one or more names.
  remove --host <name>   Remove one exact name or wildcard rule.
  list                   List blocked names.
  clear                  Remove all IPv4 filters.

Example:
  wgshift config block add --host "example.com,*.example.com"`},
	{"config block add", "--host <domain[,...]>", "Suppress IPv4 DNS answers for the specified names.", `Use a comma-separated list without spaces. A wildcard matches nested
subdomains only. Include the parent separately to block both.

Examples:
  wgshift config block add --host fb.com,abc.com
  wgshift config block add --host "*.example.com"`},
	{"config block remove", "--host <domain>", "Remove one IPv4 filter. Use the original name or wildcard.", `Example:
  wgshift config block remove --host "*.example.com"`},
	{"config block list", "", "List the blocked hosts stored in the profile.", ""},
	{"config map", "<subcommand> [flags]", "Map exact hostnames to IPv4 or IPv6 addresses. Changes apply live.", `Subcommands:
  add --host <name> --ip <ip>        Add an address.
  remove --host <name> [--ip <ip>]   Remove one address or all for the host.
  list                               List local mappings.
  clear                              Remove all local mappings.

Unmapped address families use upstream DNS. An IPv4 block takes priority.`},
	{"config map add", "--host <domain> --ip <IPv4-or-IPv6>", "Add a DNS answer for an exact name. Repeat to add more addresses.", `Examples:
  wgshift config map add --host app.example.com --ip 2001:db8::1
  wgshift config map add --host app.example.com --ip 192.0.2.1`},
	{"config map remove", "--host <domain> [--ip <IPv4-or-IPv6>]", "Remove a mapping. Omitting --ip removes all addresses for this host.", `Example:
  wgshift config map remove --host app.example.com --ip 192.0.2.1`},
	{"config map list", "", "List all IPv4 and IPv6 mappings saved in this profile.", ""},
	{"start", "", "Start WireGuard and run the selected profile in the background.", `Import a WireGuard file with "wgshift config set --wg-config wg0.conf".
For first-time setup, run "wgshift help config set".

The tunnel starts before IPv6 addresses and DNS rules are applied.
AAAA lookups retry in the background without delaying startup.
Use "wgshift status" to check the active address and routes.`},
	{"status", "", "Show the selected profile, active address, peers and routes.", `This command is read-only. For DNS checks, see "wgshift doctor --help".`},
	{"rotate", "", "Switch the running session to a random unused IPv6 subnet.", `Subnets stay marked as used until reset or automatic recycling.
Check remaining capacity with "wgshift pool status".`},
	{"stop", "", "Stop the session, clean up its network changes and close WireGuard.", `The next start resumes the last address. Pool usage is preserved.`},
	{"watch", "[--once] [--interval 2s]", "Monitor the selected profile, traffic and local schedules.", `Refresh every 2s. Use --interval with a duration of at least 1s.
Rates appear after two samples. A dash means data is unavailable.
Ctrl+C exits the monitor and leaves the tunnel running.
Use --once for one snapshot. Redirected output is always one snapshot.`},
	{"route", "<subcommand>", "Inspect IPv6 routes for the running session.", `Subcommands:
  check   Check the OS route and source address for a domain.
  list    List active domain routes, TTLs and local refresh times.

For static routes use "wgshift config route list".`},
	{"route check", "<domain> [--probe]", "Check the system AAAA answers, IPv6 path and active source address.", `Reports the selected interface and source address for each IPv6 result.
Use --probe to try TCP port 443 only on matching tunnel paths.
A failed TCP check can also mean that the site has no HTTPS service.

Example:
  wgshift route check example.com --probe`},
	{"route list", "", "Show current domain leases, remaining TTL and next local refresh.", `A mapped address has no TTL. A pending name is waiting for an answer.
Wildcard rules appear once their subdomains have been queried.`},
	{"dns", "lookup <domain>", "Compare upstream DNS with the running profile's DNS proxy.", "See wgshift dns lookup --help."},
	{"dns lookup", "<domain>", "Inspect A and AAAA records before and after DNS rules.", `This queries the upstream even for blocked or mapped names.
With no running proxy, only the system resolver is used.

Example:
  wgshift dns lookup example.com`},
	{"doctor", "[--host <domain>] [--public]", "Check the running session, WireGuard interface and IPv6 address.", `Options:
  --host <domain>   Query A and AAAA records through the system resolver.
  --public          Compare the active address with the public IPv6 address
                    seen by the configured HTTPS probe or api6.ipify.org.

Example:
  wgshift doctor --host example.com --public`},
	{"pool", "status", "Inspect address usage and excluded subnets.", `Use "wgshift config blacklist" to manage exclusions.
For previous allocations, use "wgshift history".`},
	{"pool status", "", "Show used subnets, recycling status and excluded entries.", `To manage exclusions, see "wgshift config blacklist --help".`},
	{"history", "[--limit <N>]", "List allocations with their UTC timestamp, trigger and address.", `Options:
  --limit <N>   Maximum number of entries, newest first. Default is 20.

Example:
  wgshift history --limit 5`},
	{"reset", "[--yes]", "Clear address usage so previously allocated subnets can be drawn again.", `Stop the session first. The saved profile is kept.

Daily resets keep the active IP and free the other used subnets.
Set the local time or disable the schedule while the profile is stopped.

  wgshift config set --reset-schedule 00:00
  wgshift config unset reset-schedule

Options:
  --yes   Skip confirmation. Required for non-interactive use.`},
	{"autostart", "<enable|disable>", "Manage automatic startup of the selected profile.", `Subcommands:
  enable    Start this profile at boot.
  disable   Remove automatic startup for this profile.`},
	{"autostart enable", "", "Start this profile at boot. Import its WireGuard file first.", ""},
	{"autostart disable", "", "Disable automatic startup for the selected profile.", ""},
	{"shell", "", "Open the interactive wgshift prompt in a terminal.", `Tab completes commands, options and profile names. Press Up or Down to
recall recent commands. Use Left, Right and Backspace to edit the line.
Type clear or cls to clear the screen. Ctrl+L keeps the current input.
History stays in memory for this session. Type exit or quit to leave.
The history command lists IP allocations, not typed commands.`},
	{"tray", "", "Open the wgshift notification area icon on Windows.", ""},
	{"backup", "[directory|file]", "Save a stopped profile and its pool state to a new file.", `With no path, save to your Documents folder. An existing directory
also gets an automatic file name. Existing files are never replaced.
The backup contains the WireGuard private key in plain text.
Choose a private folder outside cloud sync if needed.

Examples:
  wgshift backup
  wgshift backup "D:\Private Backups"
  wgshift backup work.json`},
	{"restore", "[directory|file] [--as <name>]", "Restore a backup into a new named profile.", `Run restore to choose a JSON backup from Documents, newest first.
Enter a number, then a new profile name. A blank line cancels.
You can also give a directory or file. Scripts must give a file and --as.
Existing profiles and the current selection stay unchanged.

Examples:
  wgshift restore
  wgshift restore "D:\Private Backups"
  wgshift restore work.json --as recovered
  wgshift config use recovered`},
	{"update", "[--apply]", "Check GitHub for a newer stable version of wgshift.", `Options:
  --apply   Download, verify size and SHA-256, then install the update.

Without --apply, check only. Run as Administrator or root.
Stop all sessions, including custom data directories, and close the tray.

Automatic selection:
  Portable         Replace the current portable binary.
  Windows setup    Run the installer in Program Files without rebooting.
  Linux DEB/RPM    Upgrade /usr/bin/wgshift with dpkg or rpm.
                   Unknown package ownership blocks the update.

The shell exits after a successful upgrade. Reopen wgshift to continue.
Profiles are preserved. Start the tunnel again when ready.

Examples:
  wgshift update
  wgshift update --apply`},
	{"version", "", "Print the installed wgshift version.", ""},
	{"about", "", "Show the application description, version, author and license.", ""},
	{"help", "[command ... | all]", "Show the command index, a specific topic or the full reference.", `Examples:
  wgshift help config
  wgshift config set --help
  wgshift config blacklist add -h
  wgshift help all

Help works without administrator privileges or a saved profile.`},
}
