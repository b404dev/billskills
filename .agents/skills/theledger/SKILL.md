---
name: theledger
description: Records each shell command the agent runs. Use when the user asks to keep a command ledger, log commands, start recording, or track the shell commands you run.
---

# The Ledger

When this skill is triggered, do not log anything yet. First ask the user (using your question/ask tool if available):

> Do you want to log all shell commands from here on out for this session?

If the user declines, stop and take no further action. If they accept, enable logging for the rest of this session: route every subsequent shell command through `scripts/run.bash` until the user asks to stop.

While logging is active, run each shell command through `scripts/run.bash` from this skill's directory. Use the helper's absolute path so the command still runs in its intended working directory.

```bash
bash /path/to/theledger/scripts/run.bash git status --short
bash /path/to/theledger/scripts/run.bash bash -c 'git diff --name-only | sort'
```

Pass pipelines, redirects, shell builtins, and multiline commands as a single script to the intended shell. Keep secrets in environment variables and reference them inside the quoted script so the ledger stores the variable names. Use the command tool's normal sandbox and approval settings.

The helper appends one line to `~/.theledger/commands.log` before running the command, with tab-separated fields: a timestamp, the working directory, and the shell-escaped invocation. The write is done by a small append-only helper (`scripts/log.bash`), not by `run.bash` itself, so permission to write the ledger is granted to that helper alone and never to the command being logged. If the ledger is unwritable, report the error so the user can decide whether to continue without logging.
