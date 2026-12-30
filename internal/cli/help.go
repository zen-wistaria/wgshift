package cli

// Help texts (DESIGN.md §10 S-01) and help-detection helpers.

const configSetOptionsBlock = `Config set options:
  --profile <name>             Profile to create or update, and select as the
                               default. Required on the first config set when no
                               profile is selected. Names: a-z, 0-9, "-", "_" (max
                               32 chars, lowercase). Uses <data-dir>/profiles/<name>;
                               "default" uses the data directory root.
  --prefix <ipv6/prefix>       IPv6 block routed to this host; its subnets are the
                               rotation pool. Example: 2001:db8:abcd:1200::/60 with
                               --loopback-prefix 64 gives 16 /64 subnets.
  --loopback-prefix <len>      Prefix length of each rotated address, longer than
                               the pool prefix (recommended: 64).
  --interface <name>           WireGuard interface used for routes and addresses.
  --interval <duration>        Time-based rotation interval (e.g. 10m, 1h). Default
                               0 or omitted on first config set disables time
                               rotation. Prefer either --interval or token rotation
                               (--auto-rotate-tokens) to avoid clashing triggers.
  --auto-rotate-tokens[=bool]  Rotate when daily OpenCode token usage crosses a
                               threshold (default false).
  --token-threshold <N>m       Token threshold in millions (e.g. 15m; default 0).

--prefix, --loopback-prefix, and --interface are required on first config set of
a profile. Later config set calls update only the flags provided and keep using
the selected default profile unless --profile is given again.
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
  config set|show|use|profiles|route|block
                               Manage profiles, routes, and blocked hosts
                               (API-01..API-05, API-11..API-13, API-16, API-17)
  start                        Start a background session (API-06)
  stop                         Stop the background session (API-14)
  rotate                       Request a manual rotation from the active session (API-07)
  status                       Show read-only status (API-08)
  reset [--yes]                Clear pool usage marks (API-09)
  version                      Show version
  about                        Show version, author, and license
  help                         Show this help

Run "wgshift config set|show|use|profiles|route|block help" for subcommand help.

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
                               Block one or more comma-separated hostnames during
                               active sessions through the OS hosts file
                               (IPv4 0.0.0.0), e.g. fb.com,abc.com.
  config block remove --host <domain>
                               Remove a hostname from the blocked list.
  config block list            List blocked hosts.

Examples:
  wgshift config set --profile work --prefix 2001:db8:abcd:1200::/60 \
    --loopback-prefix 64 --interface wg0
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

Create or update a profile and select it as the default. On the first call,
pass --profile <name> to choose the profile and --prefix, --loopback-prefix,
and --interface are required; later calls update only the flags provided and
keep using the selected default profile.

` + configSetOptionsBlock + `
Examples:
  wgshift config set --profile work \
    --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --interface wg0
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

const configBlockHelpText = `wgshift config block

Usage:
  wgshift config block <subcommand> [flags]

Manage hosts blocked while a session is running. Blocked hosts are added to the
OS hosts file as IPv4 0.0.0.0 entries during active sessions and removed on stop.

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

Add one or more hostnames to the blocked list. Each hostname is blocked during
active sessions by writing an IPv4 0.0.0.0 entry to the OS hosts file. A bad or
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
