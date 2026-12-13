# billskills

**Write your skills once. Use them with every agent.**

`billskills` installs a shared set of [agent skills](#what-you-get) into any
project in seconds — through a fast, terminal-first UI — so Codex, OpenCode,
and Claude Code all read the same instructions. Edit a skill here once, and
every project picks it up.

![billskills in action: the command is typed, a starfield title animates, then the skills picker appears](docs/hero.gif)

[![Release](https://img.shields.io/github/v/release/b404dev/billskills?label=release)](https://github.com/b404dev/billskills/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/b404dev/billskills/ci.yml?branch=main&label=ci)](https://github.com/b404dev/billskills/actions)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## Quick start

Install the prebuilt binary, then run it from the project where you want the
skills:

```bash
curl -fsSL https://raw.githubusercontent.com/b404dev/billskills/main/scripts/install.sh | bash
```

```bash
cd your-project
billskills
```

A terminal UI opens, downloads the skills, and lets you tick which skills and
which agents you want. Confirm on a final review screen and it's done.

| Agent       | Destination          |
| ----------- | -------------------- |
| Codex       | `.agents/skills/`    |
| OpenCode    | `.agents/skills/`    |
| Claude Code | `.claude/skills/`    |

## What you get

| Skill | What it does |
| --- | --- |
| `climb` | Hill-climb toward a goal: ask what you want, then make small changes and keep the ones that get closer until it's done |
| `crit` | Grill your work on system design, security, and maintainability when you ask for a critique |
| `kiss` | Write readable code: clear names, plain flow, and no abstraction the problem doesn't need |
| `ship` | GitHub dev flow for features and fixes |
| `theledger` | Keep an opt-in ledger of every shell command and tool call the agent runs |

Add a skill to this repo and it shows up the next time someone runs
`billskills`.

## Tour

Four keyboard-driven screens. `↑/↓` move, `space` toggle, `enter` continue,
`q` quit.

| Select skills | Select agents |
| --- | --- |
| ![Select skills screen: crit, kiss, and ship, each with a one-line description](docs/skills.png) | ![Select agents screen: Codex, OpenCode, and Claude Code](docs/agents.png) |

| Review destinations | Done |
| --- | --- |
| ![Review installation screen: every destination listed before anything is written](docs/confirm.png) | ![Done screen: each skill installed and where](docs/done.png) |

## Safe by default

`billskills` reviews before it writes and treats your existing setup with care.

- **Re-run to update.** Matching copies are skipped; only new skills install.
- **Your changes win.** If a copy differs from the repo, the default keeps your
  local version. Highlight that destination and press `space` to replace it —
  replacement also removes local-only files.
- **Symlinks are left alone.** Skills managed through a link or submodule
  workflow stay under that workflow.
- **Private repos work.** Set `GITHUB_TOKEN` (or `GH_TOKEN`) to fetch from a
  private repo.

Skills are prompt instructions, not executables — the installer only copies
files into the skill folders and never runs any of them.

## Try a skill

Open your agent in the project and paste one of these into the chat:

```text
$crit Review my changes before I open a pull request.
$kiss Make this function readable without changing what it does.
$ship Ship my changes on a branch called feat/add-search.
```

## Team workflow (git submodules)

Teams that want each project to pin an exact skill version can use a Git
submodule instead of the CLI — the same skills, recorded in version control.

**Add the skills to your project** (run these in the target repo):

```bash
git submodule add -b main https://github.com/b404dev/billskills.git vendor/billskills
mkdir -p .agents/skills .claude/skills
for skill in crit kiss ship; do
  ln -s "../../vendor/billskills/.agents/skills/$skill" ".agents/skills/$skill"
  ln -s "../../vendor/billskills/.agents/skills/$skill" ".claude/skills/$skill"
done
```

The links let Codex, OpenCode, and Claude Code read the skills from the same
checkout. Commit the setup and push it:

```bash
git add .gitmodules vendor/billskills .agents/skills/{crit,kiss,ship} .claude/skills/{crit,kiss,ship}
git commit -m "Add shared skills from billskills"
```

**Join a project that already uses them**, cloning with submodules:

```bash
git clone --recurse-submodules https://github.com/YOUR-TEAM/YOUR-PROJECT.git
```

**Pick up an update** from a project's root:

```bash
git submodule update --init --remote vendor/billskills
git add vendor/billskills
git commit -m "Update shared skills"
```

## Install

Prebuilt binary (macOS and Linux):

```bash
curl -fsSL https://raw.githubusercontent.com/b404dev/billskills/main/scripts/install.sh | bash
```

Prebuilt binaries for macOS, Linux, and Windows are also published on the
[releases page](https://github.com/b404dev/billskills/releases).

From Go:

```bash
go install github.com/b404dev/billskills/loader@latest
```

From source:

```bash
cd loader
go build -o billskills .
```

The installer installs to `~/.local/bin` by default and honors
`BILLSKILLS_REPO`, `BILLSKILLS_VERSION`, and `BILLSKILLS_BIN_DIR`.

## CLI reference

| Flag | Description | Default |
| --- | --- | --- |
| `-repo` | GitHub repo (`owner/name`) that hosts the skills | `b404dev/billskills` |
| `-ref` | Branch or tag to fetch | `main` |
| `-dir` | Project directory to install into | `.` |

Set `GITHUB_TOKEN` (or `GH_TOKEN`) when fetching from a private repo.

## Troubleshooting

- **`billskills` not found** — the installer prints a hint if `~/.local/bin`
  isn't on your `PATH`. Add it with `export PATH="$HOME/.local/bin:$PATH"`.
- **Private repo download fails** — set `GITHUB_TOKEN` before running.
- **`install already in progress`** — a previous run was interrupted. Inspect
  the `.billskills-*` directory the message names, then re-run.

## Contributing

Contributions are welcome — new skills, loader improvements, or docs. See
[CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
