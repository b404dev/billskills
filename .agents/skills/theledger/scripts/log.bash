#!/usr/bin/env bash
# Append-only ledger writer.
#
# Appends exactly one entry (its first argument) to ~/.theledger/commands.log.
# Kept separate from run.bash so the permission to write the ledger is granted
# to this helper alone, never to the command being logged.

entry=${1:?usage: bash log.bash ENTRY}

ledger_dir=${HOME:?}/.theledger
(
  umask 077
  if [[ ! -d $ledger_dir ]]; then
    mkdir -p -- "$ledger_dir" || exit 1
  fi
  printf '%s\n' "$entry" >> "$ledger_dir/commands.log"
) || exit 1
