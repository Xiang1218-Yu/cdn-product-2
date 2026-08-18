package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/scheduler/pkg/task"
)

type cronValidationStore struct {
	saved int
}

func (s *cronValidationStore) SaveTask(context.Context, *task.Task) error {
	s.saved++
	return nil
}
func (*cronValidationStore) GetTask(context.Context, string) (*task.Task, error) { return nil, nil }
func (*cronValidationStore) ListTasks(context.Context) ([]*task.Task, error)     { return nil, nil }
func (*cronValidationStore) DeleteTask(context.Context, string) error            { return nil }
func (*cronValidationStore) SaveTaskLog(context.Context, *task.TaskLog) error    { return nil }
func (*cronValidationStore) GetTaskLogs(context.Context, string, int64) ([]*task.TaskLog, error) {
	return nil, nil
}
func (*cronValidationStore) Close(context.Context) error { return nil }

func TestCreateTaskRejectsInvalidCronExpression(t *testing.T) {
	store := &cronValidationStore{}
	h := NewHandler(store, zap.NewNop())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(`{"name":"bad-schedule","command":"echo hi","cron_expr":"not-a-cron"}`))
	resp := httptest.NewRecorder()

	h.CreateTask(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s, want 400 for an invalid cron expression", resp.Code, resp.Body.String())
	}
	if store.saved != 0 {
		t.Fatalf("invalid task was persisted %d time(s)", store.saved)
	}
}

func TestCreateTaskAcceptsSecondsCronExpression(t *testing.T) {
	store := &cronValidationStore{}
	h := NewHandler(store, zap.NewNop())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(`{"name":"hourly","command":"echo hi","cron_expr":"0 * * * * *"}`))
	resp := httptest.NewRecorder()

	h.CreateTask(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s, want 201 for a valid seconds cron expression", resp.Code, resp.Body.String())
	}
	if store.saved != 1 {
		t.Fatalf("valid task was persisted %d time(s), want 1", store.saved)
	}
}
