---
name: climb
description: Hill-climb toward a goal — ask what the user wants to achieve, then make small changes and keep the ones that get closer until the goal is reached.
---

# Climb

Reach a goal by iterating: take the smallest step that improves things, keep it if it helps, back off if it doesn't, and repeat until the goal is reached or no step improves it.

Do not start climbing before you know the summit. Ask questions first, then run the loop.

## Phase 1 — Find the summit

Ask the user (using your question tool if available) until the goal is concrete and measurable. Get answers before changing anything.

1. **The goal.** What are you trying to achieve? Get it to one or two sentences.
2. **Done means.** How will we know it's finished? What does success look like from the outside?
3. **The measure.** What do we check each round to tell whether a change got closer? Prefer something concrete — a test passing, a number moving, an error gone, a shorter run. If nothing obvious, propose one and confirm it.
4. **The terrain.** Where are we starting from? What's already there to build on, and what's off-limits?
5. **Step size.** How big should each change be? Small and safe by default; confirm if the user wants bigger jumps.
6. **The stop line.** Is "close enough" acceptable, or must the exact goal be met? How much effort is worth spending?

If the goal is vague, ask the single question that would narrow it most, then continue. Don't ask later questions whose answers depend on earlier ones you haven't heard yet.

## Phase 2 — Climb

Run this loop until done:

1. **Measure** the current state against the measure from Phase 1.
2. **Move.** Make the smallest change likely to move the measure in the right direction.
3. **Re-measure.**
4. **Keep or back off.** Better → keep it and note what moved. Same or worse → revert it and note why, so you don't retry it.
5. **Next move.** Pick the next candidate. If you can't tell what helped, the step was too big — make it smaller.

Each round, state in one line what you changed and how the measure moved.

## Choosing moves

- Prefer the move most likely to improve the measure, not the most obvious or the first you see.
- One change at a time. If you can't tell what helped, the step was too big.
- Climb steep, not wide: keep going in a direction while it works; when it stops working, back off and try another.
- Ground every move in the goal. A change that looks nice but doesn't move the measure is not progress.

## When to stop

- **Goal reached.** The measure hits the stop line. Confirm with the user and summarize what changed.
- **Plateau.** No candidate move improves the measure. Say so plainly — this may be a local peak, not the summit. Tell the user where you stopped, what you tried, and ask whether to try bigger jumps or accept the result.
- **User says stop.** Stop immediately and summarize the current state.

When you finish, report the path you climbed: where you started, the moves that helped, and where you ended against the goal.
