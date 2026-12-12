#!/usr/bin/env bash

if (( $# == 0 )); then
  printf 'Usage: bash run.bash COMMAND [ARG ...]\n' >&2
  exit 2
fi

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)

# One line per entry: timestamp, working directory, shell-escaped command.
timestamp=$(date '+%Y-%m-%dT%H:%M:%S%z')
printf -v cmd '%q ' "$@"
printf -v entry '%s\t%s\t%s' "$timestamp" "$PWD" "${cmd% }"

# Write through the append-only helper so ledger-write permission stays
# separate from permission to run the command itself.
bash "$here/log.bash" "$entry" || exit 1

exec -- "$@"
