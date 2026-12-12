#!/usr/bin/env bash
# Append a non-shell tool call to the ledger. Used by agents that have no
# theledger plugin (Claude Code, Codex). OpenCode logs these automatically.
#
#   bash tool.bash TOOL [ARGS...]
#
# Writes one tab-separated line: timestamp, working directory, and a summary.

tool=${1:?usage: bash tool.bash TOOL [ARGS...]}
shift

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
timestamp=$(date '+%Y-%m-%dT%H:%M:%S%z')
printf -v entry '%s\t%s\t%s %s' "$timestamp" "$PWD" "$tool" "$*"
bash "$here/log.bash" "$entry"
