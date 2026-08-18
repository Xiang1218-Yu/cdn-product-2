package task

import (
	"time"

	"github.com/robfig/cron/v3"
)

type CronScheduler struct {
	parser cron.Parser
	jobs   map[string]cron.EntryID
	cron   *cron.Cron
}

func NewCronScheduler() *CronScheduler {
	parser := newCronParser()
	return &CronScheduler{
		parser: parser,
		jobs:   make(map[string]cron.EntryID),
		cron:   cron.New(cron.WithParser(parser)),
	}
}

// newCronParser builds the second-precision parser shared by the scheduler
// and the validator. Keeping a single definition means an expression that
// validates is guaranteed to be schedulable by CronScheduler.ScheduleTask,
// so the two can never drift apart.
func newCronParser() cron.Parser {
	return cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
}

func (cs *CronScheduler) Start() {
	cs.cron.Start()
}

func (cs *CronScheduler) Stop() {
	cs.cron.Stop()
}

func (cs *CronScheduler) ScheduleTask(task *Task, runFunc func()) error {
	entryID, err := cs.cron.AddFunc(task.CronExpr, runFunc)
	if err != nil {
		return err
	}

	cs.jobs[task.ID] = entryID
	return nil
}

func (cs *CronScheduler) UnscheduleTask(taskID string) {
	if entryID, exists := cs.jobs[taskID]; exists {
		cs.cron.Remove(entryID)
		delete(cs.jobs, taskID)
	}
}

func (cs *CronScheduler) GetNextRunTime(cronExpr string) (time.Time, error) {
	schedule, err := cs.parser.Parse(cronExpr)
	if err != nil {
		return time.Time{}, err
	}

	return schedule.Next(time.Now()), nil
}

// ValidateCronExpr reports whether expr is parseable with the same
// second-precision parser used to schedule tasks. CronScheduler uses this
// parser internally, so any expression accepted here is schedulable by
// CronScheduler.ScheduleTask. Callers should validate at creation time so an
// invalid expression is rejected before the task is persisted.
func ValidateCronExpr(expr string) error {
	if _, err := newCronParser().Parse(expr); err != nil {
		return err
	}
	return nil
}
