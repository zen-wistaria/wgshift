package cli

// Help texts (DESIGN.md §10 S-01) and help-detection helpers.

const configSetOptionsBlock = `Config set options:
  --profile <name>             Create or update this profile and select it.
                               Required when no default exists. Use a-z, 0-9,
                               "-" or "_" (up to 32 characters). Profiles use
                               <data-dir>/profiles/<name>. The default profile
                               named "default" uses <data-dir> itself.
  --prefix <ipv6/prefix>       IPv6 block routed to this host. Example:
                               2001:db8:abcd:1200::/60 gives 16 subnets
                               with --loopback-prefix 64.
  --loopback-prefix <len>      Prefix length for rotated addresses. Must exceed
                               the pool prefix length (recommended: 64).
  --wg-config <file.conf>      Import or replace this profile's WireGuard file.
                               Its filename sets the interface. Required before
                               start. The private key is saved in config.json.
  --interface <name>           Prepare a profile before importing a file.
  --interval <duration>        Time-based rotation interval (10m, 1h).
                               Default: 0 (disabled). Use either this timer or
                               token rotation to avoid overlapping triggers.
  --auto-rotate-tokens[=bool]  Rotate at daily OpenCode token thresholds.
                               Default: false.
  --token-threshold <N>m       Millions of tokens (e.g. 15m). Default: 0.

First set: pass --prefix, --loopback-prefix and --wg-config or --interface.
Later calls update only the supplied flags on the selected profile.
`

const usageText = `wgshift

Usage:
  wgshift <command> [flags]

Global flags (accepted at any position):
  --data-dir <path>            Override the OS data directory.

Profiles:
  Select a profile once with "wgshift config set --profile <name> ..." or
  "wgshift config use <name>". All commands, including start, then use the
  selected default profile. Named profiles live under <data-dir>/profiles/<name>.

Commands:
  doctor [--host <name>]       Diagnose tunnel, DNS and IPv6 egress
  settings [flags]             Show or edit automation and DNS settings
  pool status|blacklist        Inspect usage or exclude IPv6 subnets
  history [--limit N]          List recent allocations, newest first
  autostart enable|disable     Manage boot startup for this profile
  tray                         Open the Windows notification icon
  backup <file>                Save private config and pool state
  restore <file> --as <name>   Restore into a new named profile
  update [--apply]             Check or update a portable installation
  config set|show|use|profiles|route|block|map
                               Manage profiles, routes and DNS rules
                               (API-01..API-05, API-11..API-13, API-16, API-17)
  start                        Start WireGuard and a background session (API-06)
  stop                         Stop the session, then WireGuard (API-14)
  rotate                       Draw an unused subnet at random (API-07)
  status                       Show read-only status (API-08)
  reset [--yes]                Clear pool usage marks (API-09)
  version                      Show version
  about                        Show version, author, and license
  help                         Show this help

Run "wgshift config set|show|use|profiles|route|block|map help" for subcommand help.

` + configSetOptionsBlock + `
Config route commands:
  config route add --dst <ipv6/prefix[,...]> [--via <ipv6>] [--metric <1..9999>]
                               Add persistent routes for the configured WireGuard
                               interface; --dst is required and accepts a comma-
                               separated list of IPv6 prefixes sharing --via and
                               --metric, --via is optional (a next-hop gateway IPv6
                               address; omit it to route directly via the WireGuard
                               interface), --metric defaults to 0.
  config route remove --dst <ipv6/prefix>
                               Remove a persistent route by destination prefix.
  config route list            List configured routes.

Config block commands:
  config block add --host <domain[,...]>
                               Filter IPv4 answers in the local DNS proxy.
                               Exact names or *.suffix, e.g. fb.com,*.fb.com.
  config block remove --host <domain>
                               Remove a hostname from the blocked list.
  config block list            List blocked hosts.

Config map commands:
  config map add --host <domain> --ip <IPv4-or-IPv6>
  config map remove --host <domain> [--ip <IPv4-or-IPv6>]
  config map list              List exact DNS mappings.

Examples:
  wgshift config set --profile work --prefix 2001:db8:abcd:1200::/60 \
    --loopback-prefix 64 --wg-config wg0.conf
  wgshift config route add --dst ::/0 --via fe80::1 --metric 100
  wgshift config block add --host fb.com
  wgshift config set --interval 10m
  wgshift config use work
  wgshift start
`

const configHelpText = `wgshift config

Usage:
  wgshift config <subcommand> [flags]

Subcommands:
  set [flags]     Create or update a profile and select it as default.
  show            Show the saved profile.
  use [name]      Select the default profile (or show it when omitted).
  profiles        List existing profiles and mark the default.
  route           Manage persistent routes (add, remove, list).
  block           Manage blocked hosts (add, remove, list).
  map             Manage local DNS mappings (add, remove, list).

Run "wgshift config <subcommand> help" for subcommand help.
`

const configUseHelpText = `wgshift config use

Usage:
  wgshift config use <name>
  wgshift config use

Select an existing profile as the default. Later config edits and start use
that profile. With no name, show the current default profile.

Examples:
  wgshift config use work
  wgshift config use
`

const configProfilesHelpText = `wgshift config profiles

Usage:
  wgshift config profiles

List existing profiles and mark the selected default profile with DEFAULT=yes.
The default profile uses the data directory root; named profiles live under
<data-dir>/profiles/<name>.
`

const configSetHelpText = `wgshift config set

Usage:
  wgshift config set [flags]

Create or update a profile and select it as the default. Stop the session
before replacing its WireGuard file.

` + configSetOptionsBlock + `
Examples:
  wgshift config set --profile work \
    --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --wg-config wg0.conf
  wgshift config set --interval 10m
  wgshift config set --auto-rotate-tokens --token-threshold 15m
`

const configShowHelpText = `wgshift config show

Usage:
  wgshift config show

Show the saved profile.
`

const configRouteHelpText = `wgshift config route

Usage:
  wgshift config route <subcommand> [flags]

Manage persistent routes stored in the profile. Routes are installed on the
configured WireGuard interface when a session starts.

Subcommands:
  add --dst <ipv6/prefix[,...]> [--via <ipv6>] [--metric <1..9999>]
      Add persistent routes. --dst is required and accepts a comma-separated
      list of IPv6 prefixes sharing --via and --metric; --via is optional (a
      next-hop gateway IPv6 address; omit it to route directly via the
      WireGuard interface), --metric is 1..9999 (optional; 0 means default).
  remove --dst <ipv6/prefix>
      Remove a persistent route by destination prefix.
  list
      List configured routes.

Examples:
  wgshift config route add --dst ::/0 --via fe80::1 --metric 100
  wgshift config route add --dst 2001:db8::/48,2001:db8:1::/48
  wgshift config route remove --dst ::/0
  wgshift config route list
`

const routeAddHelpText = `wgshift config route add

Usage:
  wgshift config route add --dst <ipv6/prefix[,...]> [--via <ipv6>] [--metric <1..9999>]

Add persistent routes to the profile. Each route uses the configured WireGuard
interface as its device and is installed when a session starts. All prefixes in
one call share --via and --metric; a bad or duplicate entry rejects the whole
list without changing config.

Options:
  --dst <ipv6/prefix[,...]>   Comma-separated destination IPv6 prefixes
                              (required), e.g. ::/0 or
                              2001:db8::/48,2001:db8:1::/48.
  --via <ipv6>                Optional next-hop IPv6 gateway address, e.g. fe80::1;
                              omit it to route directly via the WireGuard interface.
  --metric <1..9999>          Route metric (optional; 0 or omitted means default).

Examples:
  wgshift config route add --dst 2001:db8::/48
  wgshift config route add --dst 2001:db8::/48,2001:db8:1::/48
  wgshift config route add --dst ::/0 --via fe80::1 --metric 100
`

const routeRemoveHelpText = `wgshift config route remove

Usage:
  wgshift config route remove --dst <ipv6/prefix>

Remove a persistent route from the profile by destination prefix.

Options:
  --dst <ipv6/prefix>   Destination IPv6 prefix to remove (required), e.g. ::/0.

Example:
  wgshift config route remove --dst ::/0
`

const routeListHelpText = `wgshift config route list

Usage:
  wgshift config route list

List the persistent routes stored in the profile.
`

const mapHelpText = `wgshift config map

Usage:
  wgshift config map add --host <domain> --ip <IPv4-or-IPv6>
  wgshift config map remove --host <domain> [--ip <IPv4-or-IPv6>]
  wgshift config map list

Map an exact hostname in the local DNS proxy. Repeat add for multiple IPs.
Omit --ip on remove to delete all addresses for the host. Unmapped address
families use upstream DNS. An IPv4 block takes priority. Changes apply on start.

Examples:
  wgshift config map add --host app.example --ip 2001:db8::1
  wgshift config map add --host app.example --ip 192.0.2.1
`

const configBlockHelpText = `wgshift config block

Usage:
  wgshift config block <subcommand> [flags]

Manage hosts blocked while a session is running. The local DNS proxy returns
no A records for listed names. AAAA queries are unaffected by the block.

Subcommands:
  add --host <domain[,...]> Add one or more comma-separated hostnames.
  remove --host <domain>    Remove a hostname from the blocked list.
  list                      List blocked hosts.

Examples:
  wgshift config block add --host fb.com
  wgshift config block add --host fb.com,abc.com
  wgshift config block remove --host fb.com
  wgshift config block list
`

const blockAddHelpText = `wgshift config block add

Usage:
  wgshift config block add --host <domain[,...]>

Add one or more hostnames to the blocked list. The local DNS proxy filters
only IPv4 answers for exact names or *.suffix during active sessions. A bad or
duplicate entry rejects the whole list without changing config.

Options:
  --host <domain[,...]>   Comma-separated hostnames to block (required),
                          e.g. fb.com or fb.com,abc.com.

Examples:
  wgshift config block add --host fb.com
  wgshift config block add --host fb.com,abc.com
`

const blockRemoveHelpText = `wgshift config block remove

Usage:
  wgshift config block remove --host <domain>

Remove a hostname from the blocked list.

Options:
  --host <domain>   Hostname to unblock (required), e.g. fb.com.

Example:
  wgshift config block remove --host fb.com
`

const blockListHelpText = `wgshift config block list

Usage:
  wgshift config block list

List the blocked hosts stored in the profile.
`

// wantsHelp reports whether the first argument requests subcommand help.
func wantsHelp(args []string) bool {
	return len(args) > 0 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help")
}
