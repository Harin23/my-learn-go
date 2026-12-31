# Learn Go at the Gopher Arcade

A hands-on Go course for people who already write JavaScript. No "what is a loop" chapters: just what's different in Go, why, and a lot of small things to build.

**The story:** an old arcade runs on a worn-out Node server, and you've been hired to rewrite it in Go. Each module fixes one part of it, from the token machine to the live leaderboard on opening night.

- **10 modules**, each with short notes, two labs, three questions and a grade
- **3 projects:** a report tool, a text adventure and a leaderboard server with a web page
- **About 40 hours.** At 4 hours a week, that's 10 weeks. (This is an estimate, so expect to be faster or slower.)
- **No dependencies:** only Go's standard library

## Start here

1. Follow [docs/setup.md](docs/setup.md). It takes about 15 minutes.
2. Open [Module 1](modules/01-hello-values/README.md).
3. Work in this loop:

```
 notes.md  ──►  labs  ──►  go run ./grade 1  ──►  answers.md  ──►  /grade 1  ──►  commit
   read        build        70 points, instant      explain         30 points        next!
```

## Commands

Run these from the course folder. They're the same on macOS, Linux and Windows.

| Command | What it does |
|---|---|
| `go run ./modules/01-hello-values/lab1-welcome` | Run a lab and see it work |
| `go test ./modules/01-hello-values/...` | Test a module quickly |
| `go run ./grade 1` | Grade module 1. Projects are `p1`, `p2` and `p3` |
| `go run ./grade` | See your progress |

In [Claude Code](docs/setup.md#4-claude-code-optional-for-reviews), started from this folder:

| Command | What it does |
|---|---|
| `/grade 1` | Runs the grader, reviews your code and answers, and records the score |
| `/hint` | A nudge when you're stuck, never the answer |
| `/quiz 1` | Five quick questions on a module |

Every unit is worth 100 points, and 70 passes. [How grading works](docs/grading.md) has the details.

## The course

| | Module | You'll fix | Coming from JS, the new idea is | Hours |
|---|---|---|---|---|
| 1 | [Hello, values](modules/01-hello-values/README.md) | The welcome sign, the token machine | Zero values, number types | 2 |
| 2 | [Flow and functions](modules/02-flow-functions/README.md) | The prize wheel, the guessing booth | Several return values, `defer` | 2.5 |
| 3 | [Slices, maps and strings](modules/03-slices-maps-strings/README.md) | The high-score board | Slices share memory | 3 |
| P1 | [**Score Report**](projects/01-score-report/README.md) | The boss's morning report | | 2 |
| 4 | [Structs, methods and pointers](modules/04-structs-pointers/README.md) | Player accounts, the claw machine | Assignment copies | 3 |
| 5 | [Interfaces](modules/05-interfaces/README.md) | The tournament | Behaviour without classes | 2.5 |
| 6 | [Errors](modules/06-errors/README.md) | The prize counter | Errors are values | 2.5 |
| 7 | [Packages, tests and generics](modules/07-packages-tests-generics/README.md) | The toolkit, the entry prices | Testing is built in | 3 |
| P2 | [**Night Shift**](projects/02-night-shift/README.md) | Your way home | | 4 |
| 8 | [Goroutines](modules/08-goroutines/README.md) | Opening the floor, the token bank | Real parallelism | 2.5 |
| 9 | [Channels, select and context](modules/09-channels/README.md) | The conveyor belt, the service desk | Talking instead of sharing | 3 |
| 10 | [JSON, files and HTTP](modules/10-json-http/README.md) | The save file, the API | Express, minus Express | 3 |
| P3 | [**The Leaderboard**](projects/03-leaderboard/README.md) | Opening night | | 6 |

Do them in order, because each module builds on the ones before it.

## Progress tracker

Tick a box when the unit has a passing score **and** you can do its exit criteria.

- [x] Setup
- [x] Module 1: Hello, values
- [x] Module 2: Flow and functions
- [ ] Module 3: Slices, maps and strings
- [ ] **Project 1: Score Report**
- [ ] Module 4: Structs, methods and pointers
- [ ] Module 5: Interfaces
- [ ] Module 6: Errors
- [ ] Module 7: Packages, tests and generics
- [ ] **Project 2: Night Shift**
- [ ] Module 8: Goroutines
- [ ] Module 9: Channels, select and context
- [ ] Module 10: JSON, files and HTTP
- [ ] **Capstone: The Leaderboard**

## What's where

```
learn-go/
├── modules/NN-topic/
│   ├── README.md        what to do, the rubric, exit criteria
│   ├── notes.md         read this first
│   ├── answers.md       three questions for you
│   ├── lab1-.../        main.go is yours, main_test.go belongs to the course
│   └── lab2-.../
├── projects/            three bigger builds, with fewer instructions
├── docs/                setup, cheat sheet, compiler errors, grading, links
├── grade/               the autograder (Go, of course)
├── grades/              your scores and reviews
├── instructor/          ⚠ solutions and teacher material. Finish the module first!
├── AGENTS.md            tells AI tools to teach, not to do the work
└── .claude/             /grade, /hint and /quiz, and the lock on your coursework
```

**Your AI is a teacher here.** It explains, hints and grades, but it won't write your labs. [How that works](docs/grading.md#ai-is-a-teacher-here).

## When you're stuck

1. Read the compiler's message from the top. [docs/compiler-errors.md](docs/compiler-errors.md) translates the common ones.
2. Follow the grader's `↳ read` line back to the notes.
3. Look it up in the [JS to Go cheat sheet](docs/js-to-go.md).
4. Run `go doc strings.Cut`. It works for the whole standard library, even offline.
5. Ask `/hint`.

Getting stuck for 20 minutes is learning. Getting stuck for 2 hours is just being stuck, so ask someone.
