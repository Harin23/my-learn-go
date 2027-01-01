# Review: Module 1

**Autograder 70/70 + review 30/30 = 100/100**

| Rubric row | Points | Why |
|---|---|---|
| Names short and clear, Go style | 5/5 | `centsPerToken` (`lab2-tokens/main.go:5`) is mixedCaps and unexported, which is right for a constant only this package uses. Every other name is clear too. |
| `:=` inside functions, `const` for the token price | 5/5 | `:=` where it belongs, and `TokensFor` and `Change` use the constant instead of a bare `25`. |
| No needless code | 5/5 | The format string in `PlayerCard` (`lab1-welcome/main.go:35`) now looks just like the line it prints. The stale `TODO` is gone, and there's no `else` after a `return`. |
| Answer 1 | 5/5 | Correct, it explains why ("division with int type drops the decimal values"), and `float64(5) / 2` is the smallest fix. |
| Answer 2 | 5/5 | Zero values, the NaN point, and a precise new bug: a player who hasn't played and one who scored 0 look the same. |
| Answer 3 | 5/5 | Weighs both sides: it catches typos that make a new variable, but it's a pain while debugging with `fmt.Println`, and you named `_` as the workaround. |

## What you did well
- You acted on every point from the first review. You also committed each fix on its own, with a clear message, which is a good Git habit.
- `AverageScore` (`lab2-tokens/main.go:19-24`) checks for zero, then converts *before* dividing. That's the central trap of this module (notes §4).
- Your Q3 answer points out that commenting out one line can set off a chain of "unused" errors. That's a real detail you can only know from trying it.

## Fix these first
Nothing needed for this module.

## Your answers
All three are correct, give the reason, and are specific. Q2's played-versus-not-played example is exactly the kind of case that makes an answer convincing.

## One thing to try
In a scratch folder, write `var total int` and `var games int`, then print `total / games` and `float64(total) / float64(games)`. Predict both before you run them. One of them crashes and the other doesn't. Notes §4 says why.
