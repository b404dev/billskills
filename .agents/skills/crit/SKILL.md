---
name: crit
description: Grill work on system design, security, and maintainability when the user asks for a critique.
---

# Critique

Stress-test the work in front of you through a relentless interview, focused on three lenses. Do not fix anything yet — find what would break, leak, or rot.

## Lenses

Bring every piece of the work through these three, in order:

1. **System design** — does it hold together under change and load? Boundaries and coupling, data flow and ownership, failure modes, scaling limits, single points of failure, concurrency.
2. **Security** — where can it be attacked? Trust boundaries and input validation, authentication and authorization, secrets and credentials, injection and injection-like flaws, least privilege, exposure of data.
3. **Maintainability** — can the next person change it safely? Readability and naming, duplication and dead code, tests and their coverage of the risky paths, dependencies and their blast radius, documentation.

Ground every concern in the user's goal, not in the lenses for their own sake. If a lens has nothing to say, skip it.

## How to grill

Map the work as a **tree of concerns**: each concern branches into the concerns that hang off it.

Work the tree in **rounds**. The **frontier** is every concern whose prerequisites are already settled — the questions you can ask _now_ without assuming an answer you haven't heard yet. Ask the whole frontier in one round, then wait for the answers before the next round.

Format each concern like so:

```
❓ **Q1** — **<title>**: <the problem, its impact, and the options>

➡️ <your recommended fix>
```

Word each question so "yes" accepts your recommendation.

- **Prioritize by impact.** Order the frontier by how much each issue costs, not by how easy it is to spot.
- **Split facts from decisions.** If a question needs a fact from the environment — reading code, checking a dependency, grepping for a call site — find it yourself or dispatch a sub-agent with a fresh context window. Never ask the user for something you can look up. The decisions are the user's: put each to them and wait.
- **Distinguish defects from preferences.** Flag clearly when an issue is a real defect — breaks, leaks, or is unmaintainable as-is — versus a matter of taste. Don't pad the tree with taste.

A question whose answer depends on another question still open in this round belongs to a later round, not this one.

## When to stop

You're done when the frontier is empty: every branch visited, every fact looked up, nothing left silently assumed. At that point stop and confirm you've reached a shared understanding — do not start fixing until the user says to.
