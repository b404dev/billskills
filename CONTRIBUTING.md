# Contributing to billskills

Thanks for helping out. This repo ships both the skills installed by default and
the `loader/` CLI that installs them.

## Layout

- `.agents/skills/` — the skills. Each is a folder with a `SKILL.md`, read
  natively by Codex and OpenCode.
- `.claude/skills/` — symlinks so Claude Code reads the same skills.
- `loader/` — the Go CLI (Bubble Tea TUI) that fetches and installs skills.
- `scripts/install.sh` — the curl installer.
- `docs/` — the `.tape` scripts and rendered demo assets for the README.

## Adding a skill

1. Create `.agents/skills/<name>/SKILL.md` with YAML frontmatter first:

   ```markdown
   ---
   name: <lowercase-name>
   description: <one line, third person, matching the tone of the others>
   ---

   # <Title>

   ...skill instructions...
   ```

2. Link it for Claude Code:

   ```bash
   mkdir -p .claude/skills
   ln -s ../../.agents/skills/<name> .claude/skills/<name>
   ```

3. Open a pull request. The skill becomes installable in the next release.

The loader parses `name` and `description` from the frontmatter. The name must
be a single, lowercase, file-safe slug — no slashes, no leading `.billskills-`.

## Local development

```bash
cd loader
go test ./...        # full suite, no TTY or network needed
go build -o billskills .
```

Run it against a project:

```bash
cd /path/to/some/project
/path/to/billskills
```

`-repo`, `-ref`, and `-dir` flags are documented in the README.

## Safety model

The loader stages each skill, re-checks that the source and destination haven't
changed since review, and exchanges directories atomically. Symlinked and
submodule setups are left untouched. Preserve this when changing `install.go`.

## Releases

Pushing to `main` — including merging a PR — automatically tags and releases
the next patch version with prebuilt binaries; there's nothing to do by hand.
To cut a major or minor bump instead, run the "Release" workflow manually and
pick a bump.

## Docs

README demo assets come from `docs/*.tape`. Regenerate them with
`./scripts/render-demo.sh` after changing the UI. It needs `vhs`, `ttyd`,
`ffmpeg`, and a Chromium-based browser (set `ROD_BROWSER_BIN` if your browser
isn't on the `PATH`).
