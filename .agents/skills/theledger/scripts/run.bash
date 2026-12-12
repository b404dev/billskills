#!/usr/bin/env bash

if (( $# == 0 )); then
  printf 'Usage: bash run.bash COMMAND [ARG ...]\n' >&2
  exit 2
fi

ledger_dir=${HOME:?}/.theledger
(
  umask 077
  if [[ ! -d $ledger_dir ]]; then
    mkdir -p -- "$ledger_dir" || exit 1
  fi
  printf -v entry '%q ' "$@"
  printf '%s\n' "${entry% }" >> "$ledger_dir/commands.log"
) || exit 1

exec -- "$@"
