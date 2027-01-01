# Review: Module 2

**Autograder 70/70 + review 30/30 = 100/100**

| Rubric row | Points | Why |
|---|---|---|
| `switch` for the score tiers, jackpot can't be missed | 5/5 | `TicketsFor` (`lab1-prize-wheel/main.go:16-27`) puts the `score%777 == 0` case before every tier that 777 or 1554 could match. Putting `score < 100` first is also a neat way to rule out 0 as a jackpot without writing a separate check. |
| Early returns keep the normal path unindented | 5/5 | `Play` (`lab2-guessing-booth/main.go:29-40`) returns as soon as it's over, and `Judge` returns straight from each case. Nothing is nested more deeply than it needs to be. |
| `defer` in `RunRound` | 5/5 | `defer log("lights off")` (`lab2-guessing-booth/main.go:56`) comes right after "lights on", with a single copy of the line. |
| Answer 1 | 5/5 | Correct, it says why (an earlier case is met first), and 777 paying 12 with no jackpot is a good example. |
| Answer 2 | 5/5 | Names something good about each, and the example of putting close right after open shows the idea well. |
| Answer 3 | 5/5 | Heap, a separate count for each counter, and now the reason too: the compiler sees that the variable outlives `NewCounter`, so it isn't put in that function's stack frame. |

## What you did well
- Ruling out low scores first in `TicketsFor` (`lab1-prize-wheel/main.go:17`) handles the "but not 0" rule with no extra code. That's a thoughtful order, not just a working one.
- You acted on both style tips (`if correct`, `count++`) and committed each as a separate, clearly named change.

## Fix these first
Nothing needed for this module.

## Your answers
1. Fully right, with a concrete score.
2. Good on both sides. The "doesn't have to wait for the whole function" point about `finally` is exactly the trade-off.
3. The stack-frame explanation is a step beyond what the notes cover. What makes the compiler decide that is that the returned function still refers to the variable.

## One thing to try
Run `go build -o /dev/null -gcflags=-m ./modules/02-flow-functions/lab2-guessing-booth` and look for `moved to heap: count`. That's the compiler telling you the decision you described in answer 3.
