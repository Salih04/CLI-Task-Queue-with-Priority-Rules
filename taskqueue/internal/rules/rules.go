package rules

import (
	"fmt"

	"github.com/Salih04/CLI-Task-Queue-with-Priority-Rules/internal/task"
)

type EvalResult struct {
	CanRun bool
	Skip   bool
	Reason string
}

// Validate checks that every ID in DependsOn and SkipIfFailed belongs to a
// known task. Call it before running anything.
func Validate(tasks []*task.Task, registry map[string]*task.Task) error {
	for _, t := range tasks {
		for _, id := range t.DependsOn {
			if _, ok := registry[id]; !ok {
				return fmt.Errorf("task %q (%s) depends on unknown task ID %q", t.Name, t.ID, id)
			}
		}
		for _, id := range t.SkipIfFailed {
			if _, ok := registry[id]; !ok {
				return fmt.Errorf("task %q (%s) lists unknown task ID %q in SkipIfFailed", t.Name, t.ID, id)
			}
		}
	}
	return nil
}

func Evaluate(t *task.Task, registry map[string]*task.Task) EvalResult {
	// A dependency that failed or was skipped will never complete,
	// so this task is skipped too.
	for _, id := range t.DependsOn {
		dep := registry[id]
		if dep.Status == task.Failed || dep.Status == task.Skipped {
			return EvalResult{Skip: true, Reason: "dependency " + id + " did not complete"}
		}
	}
	for _, id := range t.DependsOn {
		dep := registry[id]
		if dep.Status != task.Completed {
			return EvalResult{CanRun: false}
		}
	}
	for _, id := range t.SkipIfFailed {
		dep := registry[id]
		if dep.Status == task.Failed {
			return EvalResult{Skip: true}
		}
		// If dep hasn't finished yet, wait - don't skip prematurely
		if dep.Status == task.Pending || dep.Status == task.Running {
			return EvalResult{CanRun: false}
		}
	}
	return EvalResult{CanRun: true}

}
