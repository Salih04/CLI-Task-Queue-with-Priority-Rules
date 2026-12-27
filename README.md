# CLI Task Queue with Priority Rules

A small Go program that runs a set of tasks in rounds. A task can wait for other tasks, be skipped if another task failed, and run at the same time as other ready tasks using goroutines. I wrote it in May 2026 to learn Go, so it is a learning project and not a library.

```mermaid
flowchart TD
    A["Pending tasks"] --> B{"Evaluate<br/>each task"}
    B -->|"dependency<br/>not completed"| W["Wait for<br/>next round"]
    B -->|"a needed task<br/>failed or<br/>was skipped"| S["Mark skipped"]
    B -->|"rules satisfied"| R["Run as<br/>goroutine"]
    R --> J["Wait for all<br/>running tasks"]
    W --> N{"Any task<br/>still pending?"}
    S --> N
    J --> N
    N -->|"yes"| B
    N -->|"no"| D["Print results"]
```

## What it does

`taskqueue/cmd/main.go` defines four demo tasks and runs them:

- `salih` has no rules and takes 2 seconds.
- `ayşe` depends on `salih`.
- `mehmet` runs and then fails on purpose.
- `meltem` is skipped if `mehmet` failed.

Before the first round, `rules.Validate` rejects any task that names an unknown task ID. Each round, `rules.Evaluate` then decides for every pending task whether it must wait, be skipped or run. A task whose dependency failed or was skipped is skipped too. All tasks that are ready start together as goroutines, and the program waits for them before the next round. It stops when no task is pending and prints each task's final status.

## Run it

You need Go 1.26 or newer (see `taskqueue/go.mod`). I ran it with Go 1.27.5.

```bash
cd taskqueue
go run ./cmd
```

This is the output from my run. The order of the first two `[RUN]` lines can change, because those tasks start at the same time.

```txt
[RUN] mehmet
 Connecting to database... 
[RUN] salih
 Connecting to database... 
[FAIL] mehmet - Schema Invalid!
[SKIP] meltem
[RUN] ayşe
 Connecting to database... 

===== RESULTS =====
 salih -> COMPLETED
 ayşe -> COMPLETED
 mehmet -> FAILED
 meltem -> SKIPPED
```

## Code layout

| Path | Contents |
| --- | --- |
| `taskqueue/cmd/main.go` | Demo tasks and the round loop |
| `taskqueue/internal/task` | `Task`, the `Status` enum (`iota`) and a `TaskState` struct for JSON |
| `taskqueue/internal/rules` | `Validate` (unknown IDs) and `Evaluate` (dependency and skip-if-failed rules) |
| `taskqueue/internal/queue` | A priority queue built on `container/heap` |

## Limitations

I checked each of these by running the code.

The demo output above comes from the repository code. The cases for a failed or skipped dependency, an unknown ID and a cycle I ran in a scratch copy with extra tasks added, because the repository has no tests.

- **Priority has no effect yet.** The heap queue in `internal/queue` is written but `main.go` never uses it. Tasks are checked in the order they appear in the slice, and every ready task runs at once.
- **A dependency cycle hangs the program.** If task X depends on Y and Y on X, neither becomes runnable and the loop never ends. `Validate` only checks that IDs exist, not that the graph has no cycle.
- **No JSON save or load.** `TaskState` is defined but not used, and its `Priority` is a `string` while `Task.Priority` is an `int`.
- **No tests, and no command line.** The tasks are hard-coded in `main.go`.

## What I would do next

1. Use the queue in `main.go` so priority decides which ready task starts first.
2. Detect dependency cycles in `Validate`.
3. Add tests for `rules.Evaluate` and `rules.Validate`, then JSON save and load, then real CLI commands.

## Context

Solo learning project, written on 13 May 2026.
