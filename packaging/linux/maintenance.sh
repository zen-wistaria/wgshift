#!/bin/sh
set -eu
# During upgrade the old executable and its session protocol are still in place.
if [ -x /usr/bin/wgshift ]; then
    case "${1:-}" in
        remove|0) /usr/bin/wgshift --wgshift-uninstall ;;
        *) /usr/bin/wgshift --wgshift-maintenance ;;
    esac
fi
