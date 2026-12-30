#!/bin/sh
set -eu
# During upgrade the old executable and its session protocol are still in place.
if [ -x /usr/bin/wgshift ]; then
    /usr/bin/wgshift --wgshift-maintenance
fi
