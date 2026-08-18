package task

import (
	"errors"
	"testing"
)

func TestAddTaskRejectsMissingDependency(t *testing.T) {
	dag := NewDAG()
	child := NewTask("publish", "echo publish", "")
	child.ID = "publish"
	child.DependsOn = []string{"missing-parent"}

	if err := dag.AddTask(child); !errors.Is(err, ErrDependencyNotMet) {
		t.Fatalf("AddTask error=%v, want ErrDependencyNotMet", err)
	}
	if _, err := dag.GetTask(child.ID); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("missing dependency task was retained in DAG: %v", err)
	}
}
