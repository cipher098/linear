package worker

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/hibiken/asynq"
)

const (
	TypeNotifyIssueAssigned  = "TypeNotifyIssueAssigned"
	TypeNotifyCommentAdded   = "TypeNotifyCommentAdded"
	TypeCycleAutoComplete    = "TypeCycleAutoComplete"
	TypeNotifyCycleEndingSoon = "TypeNotifyCycleEndingSoon"
)

// Worker runs Asynq background job consumers.
type Worker struct {
	server *asynq.Server
	mux    *asynq.ServeMux
	logger *slog.Logger
}

// New creates a new Asynq worker.
func New(redisOpt asynq.RedisClientOpt, concurrency int, logger *slog.Logger) *Worker {
	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: concurrency,
		Logger:      &asynqLogger{logger},
	})
	mux := asynq.NewServeMux()
	return &Worker{server: srv, mux: mux, logger: logger}
}

// Register registers all job handlers.
func (w *Worker) Register() {
	w.mux.HandleFunc(TypeNotifyIssueAssigned, w.handleNotifyIssueAssigned)
	w.mux.HandleFunc(TypeNotifyCommentAdded, w.handleNotifyCommentAdded)
	w.mux.HandleFunc(TypeCycleAutoComplete, w.handleCycleAutoComplete)
	w.mux.HandleFunc(TypeNotifyCycleEndingSoon, w.handleNotifyCycleEndingSoon)
}

// Start starts the worker server.
func (w *Worker) Start() error {
	w.Register()
	return w.server.Run(w.mux)
}

// Stop gracefully shuts down the worker.
func (w *Worker) Stop() {
	w.server.Shutdown()
}

func (w *Worker) handleNotifyIssueAssigned(_ context.Context, t *asynq.Task) error {
	var payload map[string]string
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return err
	}
	w.logger.Info("job: notify issue assigned",
		slog.String("issue_id", payload["issue_id"]),
		slog.String("assignee_id", payload["assignee_id"]),
	)
	// TODO: fetch issue and user, send email via email service
	return nil
}

func (w *Worker) handleNotifyCommentAdded(_ context.Context, t *asynq.Task) error {
	var payload map[string]string
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return err
	}
	w.logger.Info("job: notify comment added",
		slog.String("comment_id", payload["comment_id"]),
		slog.String("issue_id", payload["issue_id"]),
	)
	// TODO: fetch comment, issue, users; send email to assignee + creator (skip commenter)
	return nil
}

func (w *Worker) handleCycleAutoComplete(_ context.Context, t *asynq.Task) error {
	w.logger.Info("job: cycle auto complete check")
	// TODO: query active cycles with end_date < now, set status = completed
	return nil
}

func (w *Worker) handleNotifyCycleEndingSoon(_ context.Context, t *asynq.Task) error {
	var payload map[string]string
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return err
	}
	w.logger.Info("job: notify cycle ending soon",
		slog.String("cycle_id", payload["cycle_id"]),
	)
	// TODO: fetch team members, send email notification
	return nil
}

// asynqLogger adapts slog.Logger to asynq.Logger interface.
type asynqLogger struct {
	log *slog.Logger
}

func (l *asynqLogger) Debug(args ...interface{}) { l.log.Debug("asynq", slog.Any("msg", args)) }
func (l *asynqLogger) Info(args ...interface{})  { l.log.Info("asynq", slog.Any("msg", args)) }
func (l *asynqLogger) Warn(args ...interface{})  { l.log.Warn("asynq", slog.Any("msg", args)) }
func (l *asynqLogger) Error(args ...interface{}) { l.log.Error("asynq", slog.Any("msg", args)) }
func (l *asynqLogger) Fatal(args ...interface{}) { l.log.Error("asynq fatal", slog.Any("msg", args)) }
