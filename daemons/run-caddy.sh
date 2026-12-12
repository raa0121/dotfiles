#!/bin/bash
# Usage: run-caddy.sh <dir> [caddy.exe]
#
# Runs, in the foreground, the Caddy whose Caddyfile is in <dir>. The binary
# defaults to <dir>/caddy.exe.
set -eu
PATH=/usr/bin:$PATH

cd "$1"
caddy=${2:-./caddy.exe}

# Instances sharing the default XDG directories overwrite each other's
# autosave.json, so each keeps its own under <dir>. Caddy is a native
# program: give it Windows paths.
export XDG_DATA_HOME XDG_CONFIG_HOME
XDG_DATA_HOME=$(cygpath -w "$PWD/data")
XDG_CONFIG_HOME=$(cygpath -w "$PWD/config")

exec "$caddy" run --config Caddyfile --adapter caddyfile
