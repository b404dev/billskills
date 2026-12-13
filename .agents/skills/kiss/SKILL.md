---
name: kiss
description: Write, refactor, and review code for human readability — clear names, plain control flow, and no abstractions beyond what the problem needs.
---

# Write code people can read

Default to the boring, obvious version. Cleverness is a cost the next reader pays.

## Names

- Name things by what they hold or do: `pending_orders`, `parse_price`, `order_total`. Never `x`, `d`, `tmp`, `data`, `res`, `val`, `obj`, `item` when a real word fits.
- Single letters only for a tight numeric loop index (`for i in range(3)`). Name everything else.
- Booleans are questions: `has_shipping_address`, `is_paid`. Never `flag`, `check`, `mode`.
- If a name needs a comment to explain it, rename it instead.

```python
# no
def f(d, m=0):
    t = 0
    for x in d:
        if x["s"] == m:
            t += x["a"]
    return t

# yes
def total_for_status(orders, status):
    return sum(order["amount"] for order in orders if order["status"] == status)
```

## Flow

- Straight lines beat chains: a loop with a named result is usually clearer than a nested comprehension, `reduce`, or a clever one-liner.
- Early returns over nested `if`.
- Keep each function to one purpose.
- Pass what the function needs, not a bag of options. Instead of `render(user, compact=False)`, write `render_user` and `render_user_compact`.

## Abstraction

- Write the function first. Add a class, base class, factory, or generic layer only when a second real caller exists.
- Abstract on the third repetition, not the first guess.
- Five duplicated obvious lines are cheaper than a helper every future reader must trace.
- No metaprogramming, dynamic attribute tricks, or decorator stacks when plain code works.

## Behaviour

- Preserve observable behaviour: results, ordering, errors, and edge cases. If you change it on purpose, say so in one line.
- Leave unrelated code alone — no drive-by renames, reformatting, or "while I'm here" cleanup.
- Match the surrounding file's naming, style, and idioms, even if you would do it differently.

## In review

Point at the specific line and the plain alternative. Do not demand abstractions the code does not need.

## Output

Just the code, plus at most one line about a real tradeoff or behaviour change. Do not restate what the code does.
