---
name: theledger
description: Records each shell command and tool call the agent runs. Use when the user asks to keep a command ledger, log commands, start recording, track what you run, or audit a session.
---

# The Ledger

When this skill is triggered, do not log anything yet. First ask the user (using your question/ask tool if available):

> Do you want to log everything from here on out for this session?

If the user declines, stop and take no further action.

## Enable

If the user accepts, enable logging for the rest of this session:

1. Create the opt-in flag. This is a control action, not something to log:

   ```bash
   mkdir -p ~/.theledger && touch ~/.theledger/on
   ```

2. Tell the user logging is on and that entries are appended to
   `~/.theledger/commands.log`.

## While logging is active

**In OpenCode**, the bundled plugin sees the flag and appends one line per tool
call — `read`, `grep`, `glob`, `edit`, `write`, `webfetch`, `websearch`,
`bash`/`shell`, and so on — automatically. You do not need to wrap shell
commands through `run.bash`; the plugin records them too. If the plugin is not
loaded, fall back to the instructions below.

**In other agents (Claude Code, Codex)** there is no plugin, so:

- Route every shell command through `scripts/run.bash`, using its absolute path
  so the command still runs in its intended working directory:

  ```bash
  bash /path/to/theledger/scripts/run.bash git status --short
  bash /path/to/theledger/scripts/run.bash bash -c 'git diff --name-only | sort'
  ```

- For a non-shell action (a read, search, or edit), append a line yourself:

  ```bash
  bash /path/to/theledger/scripts/tool.bash read path/to/file
  ```

Pass pipelines, redirects, shell builtins, and multiline commands to `run.bash`
as a single script to the intended shell. Keep secrets in environment variables
and reference them inside the quoted script so the ledger stores the variable
names.

## Stop

When the user asks to stop, disable logging:

```bash
rm -f ~/.theledger/on
```

and stop routing commands through `run.bash` (in agents without the plugin).

## Ledger format

Each line in `~/.theledger/commands.log` is tab-separated: a timestamp, the
working directory, and the invocation. `run.bash` writes a shell-escaped
command; the plugin writes `TOOL input`, with large fields (file contents,
diffs) reduced to a length so the ledger stays readable.

If the ledger is unwritable, report the error so the user can decide whether to
continue without logging. Plugin write failures surface in the OpenCode server
log (`~/.local/share/opencode/log/opencode.log`).

## Installing the OpenCode plugin

For OpenCode to log non-shell tools, load the bundled plugin by adding it to
your `opencode.json(c)`:

```jsonc
{
  "plugins": [".agents/skills/theledger/opencode-plugin"]
}
```

Use the path where this skill lives; absolute paths work too. The plugin only
writes while `~/.theledger/on` exists, so it is safe to leave loaded.

Base directory for this skill: /home/bill/Github/billskills/.agents/skills/theledger
Relative paths in this skill (e.g., `scripts/`, `opencode-plugin/`) are relative to this base directory.
