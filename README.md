# billskills

Use the same three skills across your projects. You edit them here once. Each project uses a Git submodule to record the version its team shares.

## 1. Add the skills to your project

Open a terminal at the root of the Git repo **where you want to use the skills**. For example, if you're adding them to `my-app`, run the commands in `my-app`. Paste this block once in Bash or Zsh on macOS or Linux.

```bash
git submodule add -b main https://github.com/b404dev/billskills.git vendor/billskills
mkdir -p .agents/skills .claude/skills
for skill in crit kiss ship; do
  ln -s "../../vendor/billskills/.agents/skills/$skill" ".agents/skills/$skill"
  ln -s "../../vendor/billskills/.agents/skills/$skill" ".claude/skills/$skill"
done
```

The links let Codex, OpenCode and Claude Code read the skills from the same checkout. To check the setup, run the command below. You should see the critique instructions.

```bash
cat .agents/skills/crit/SKILL.md
```

Commit the setup and push your branch so teammates can use it too.

```bash
git add .gitmodules vendor/billskills .agents/skills/{crit,kiss,ship} .claude/skills/{crit,kiss,ship}
git commit -m "Add shared skills from billskills"
```

## 2. Try a skill

Open Codex in your project. Paste one example into **the Codex chat**.

**Get feedback on your changes**

```text
$crit Review my changes before I open a pull request.
```

**Simplify a plan**

```text
$kiss Simplify the plan above while keeping the requirements.
```

**Commit and push your work** (uses your configured GitHub account)

```text
$ship Ship my changes on a branch called feat/add-search.
```

## 3. Join a project that already uses these skills

When cloning the **project**, include `--recurse-submodules` to download its skills too. Replace the example URL with your project's clone URL.

```bash
git clone --recurse-submodules https://github.com/YOUR-TEAM/YOUR-PROJECT.git
```

Already cloned the project? Run this inside it on the branch that contains the setup.

```bash
git pull
git submodule update --init
```

## 4. Pick up a skill update

Edit the skill in this repo and merge it into `main`. When a project is ready for the update, run this from that project's root and push the resulting commit through your usual workflow.

```bash
git submodule update --init --remote vendor/billskills
git add vendor/billskills
git commit -m "Update shared skills"
```

Teammates can then use the two commands in step 3 to pull the version you selected.
