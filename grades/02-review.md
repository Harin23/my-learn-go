# Review: Module 2

**Autograder 70/70 + review 29/30 = 99/100**

| Rubric row | Points | Why |
|---|---|---|
| `switch` for the score tiers, jackpot can't be missed | 5/5 | `TicketsFor` (`lab1-prize-wheel/main.go:16-27`) puts the `score%777 == 0` case before every tier that 777 or 1554 could match. Putting `score < 100` first is also a neat way to rule out 0 as a jackpot without writing a separate check. |
| Early returns keep the normal path unindented | 5/5 | `Play` (`lab2-guessing-booth/main.go:29-40`) returns as soon as it's over, and `Judge` returns straight from each case. Nothing is nested more deeply than it needs to be. |
| `defer` in `RunRound` | 5/5 | `defer log("lights off")` (`lab2-guessing-booth/main.go:56`) comes right after "lights on", with a single copy of the line. |
| Answer 1 | 5/5 | Correct, it says why (an earlier case is met first), and 777 paying 12 with no jackpot is a good example. |
| Answer 2 | 5/5 | Names something good about each, and the example of putting close right after open shows the idea well. |
| Answer 3 | 4/5 | "On the heap", and "each counter has its own" are both right. What's missing is *why* the count outlives `NewCounter`. "In the scope of that initialization" describes where it lives, not what keeps it alive. |

## What you did well
- Ruling out low scores first in `TicketsFor` (`lab1-prize-wheel/main.go:17`) handles the "but not 0" rule with no extra code. That's a thoughtful order, not just a working one.
- `Countdown` (`lab1-prize-wheel/main.go:32-38`) starts from `"GO!"` and adds to the front of it, so `from == 0` needs no special case.

## Fix these first
The review rubric is fully met. Two small habits to work on:
1. **`correct == true`** (`lab2-guessing-booth/main.go:35`). `correct` is already a `bool`, and `if` takes a `bool` directly (Module 1 notes §3). You already write it the short way in `main` on line 81, so pick one style and use it everywhere.
2. **`count += 1`** (`lab2-guessing-booth/main.go:47`) works, but Go has an increment statement for this. Notes §2 explains how it differs from JS.

## Your answers
1. Fully right, with a concrete score.
2. Good on both sides. The "doesn't have to wait for the whole function" point about `finally` is exactly the trade-off.
3. The facts are right. Think about what the returned function holds on to, and why Go can't throw `n` away when `NewCounter` returns. Notes §6 has an example that shows it.

## One thing to try
In `RunRound`, add a second `defer log("...")` just after the first one, with a different message, and make `play` panic. Predict the order the two messages print in before you run it. Then remove it again.
