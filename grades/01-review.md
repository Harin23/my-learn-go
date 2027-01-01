# Review: Module 1

**Autograder 70/70 + review 24/30 = 94/100**

| Rubric row | Points | Why |
|---|---|---|
| Names short and clear, Go style | 4/5 | Everything reads well except `CENTS_PER_TOKEN` (`lab2-tokens/main.go:6`). Screaming snake case is the one style the rubric rules out, and the capital letter also exports it (notes §7), which this constant doesn't need. |
| `:=` inside functions, `const` for the token price | 5/5 | `:=` where it belongs, and no bare `25` anywhere: `TokensFor` and `Change` both use the constant. |
| No needless code | 4/5 | `separator` in `PlayerCard` (`lab1-welcome/main.go:35`) is an extra variable that makes the format string harder to read than writing `" | "` straight into it. The leftover `// TODO` comment at `lab2-tokens/main.go:5` should go too. No `else` after a `return` anywhere, which is good. |
| Answer 1 | 4/5 | Correct and working fix. The "why" is only hinted at (see below). |
| Answer 2 | 4/5 | Right idea and a concrete benefit (NaN). The new bug is stated vaguely. |
| Answer 3 | 3/5 | A clear opinion, but the reasoning is one line and weighs only one side. |

## What you did well
- `Greeting` (`lab1-welcome/main.go:11-14`) reassigns `name` and keeps a single `return`. That's tidy, and it avoids repeating the whole welcome string.
- `AverageScore` (`lab2-tokens/main.go:21-24`) checks for zero first, then converts *before* dividing. That's exactly the trap in notes §4, and you avoided it.
- The note you added above `Marquee` about `len` counting bytes shows you read past the exercise. Module 3 picks this up.

## Fix these first
1. **The constant's name.** Go names are mixedCaps, even for constants. Look at how `maxLives` is written in notes §2, and think about whether anything outside this package needs the token price (notes §7).
2. **The `separator` variable.** Ask yourself whether someone reading `PlayerCard` understands the output faster with it or without it. The goal of the "no needless code" row is a format string that looks like the line it prints.
3. **Stale `TODO` comments.** Once a TODO is done, delete the comment, or it misleads the next reader.

## Your answers
1. The fix is right. The question also asks *why* it prints 2: say what `5 / 2` is on its own, before `float64` ever sees it. It's also worth asking whether both conversions are needed for the "smallest" fix.
2. Zero values and the NaN point are right. For the new bug, try to be precise: what two situations look identical when a value defaults to 0? A game score makes a good example.
3. "Prevents dead code" is a fair reason. A stronger answer also says what it costs you, for example while you're in the middle of experimenting, and then decides whether it's worth it.

## One thing to try
In a scratch folder, write `var total int`, `var games int`, then print `total / games` and `float64(total) / float64(games)`. Predict both before running. One of them crashes and the other doesn't. Notes §4 says why.
