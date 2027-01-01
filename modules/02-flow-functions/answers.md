# Module 2 answers

Two to four sentences each, in your own words.

**1. In `TicketsFor`, what goes wrong if the jackpot case comes last? Give a score that shows it.**

Your answer: If jackpot case comes last then one of the other cases will always be met first. example if score is 777 then the larger than 500 case will be met first returning 12 tickets and false for jackpot.

**2. Compare `defer` with `try/finally` in JS. What's one thing you like better about each?**

Your answer: try/finally runs at the block level. It runs soon as that block finishes and doesn't have to wait for the whole function to complete. defer is cleaner to read as it can be placed right after the line it is cleaning up. For example reading a file, close can be put right after open line.

**3. `NewCounter` returns a function that remembers `n` after `NewCounter` has finished. Where does `n` live, and would two counters share it?**

Your answer: it lives in the scope of that initialization of that counter. So on the heap for that function it would be in that counter's scope. Any new initializations of counter would have their own state on the memory heap independently.
The compilor sees that it outlives NewCounter. so it ensures that compiled code puts that var directly on the heap instead of inside the NewCounter's stack frame to ensure it survives.
