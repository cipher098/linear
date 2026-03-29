// @title           Linear API
// @version         1.0
// @description     Self-hosted Linear clone — project management backend.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  MIT

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and your JWT token.

package main

import (
	_ "github.com/gothi/linear/src/docs"
	"context"
	"log/slog"
	"os"

	"github.com/gothi/linear/config"
	deliveryhttp "github.com/gothi/linear/src/delivery/http"
	"github.com/gothi/linear/src/delivery/http/handler"
	"github.com/gothi/linear/src/delivery/worker"
	"github.com/gothi/linear/src/external/cache"
	"github.com/gothi/linear/src/external/cipher"
	"github.com/gothi/linear/src/external/email"
	"github.com/gothi/linear/src/external/queue"
	"github.com/gothi/linear/src/external/token"
	"github.com/gothi/linear/src/internal/repository/postgres"
	"github.com/gothi/linear/src/internal/usecase/auth"
	"github.com/gothi/linear/src/internal/usecase/comment"
	"github.com/gothi/linear/src/internal/usecase/cycle"
	"github.com/gothi/linear/src/internal/usecase/invite"
	"github.com/gothi/linear/src/internal/usecase/issue"
	"github.com/gothi/linear/src/internal/usecase/label"
	"github.com/gothi/linear/src/internal/usecase/milestone"
	"github.com/gothi/linear/src/internal/usecase/notification"
	"github.com/gothi/linear/src/internal/usecase/project"
	"github.com/gothi/linear/src/internal/usecase/team"
	useruc "github.com/gothi/linear/src/internal/usecase/user"
	"github.com/gothi/linear/src/internal/usecase/workspace"
	"github.com/gothi/linear/src/pkg/logger"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	// 1. Load config
	cfg := config.Load()

	// Logger
	log := logger.New(cfg.App.Env)

	// 2. Connect DB
	db, err := pgxpool.New(context.Background(), cfg.DB.DSN)
	if err != nil {
		log.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(context.Background()); err != nil {
		log.Error("failed to ping database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	log.Info("connected to database")

	// 2b. Connect Redis
	var redisClient *redis.Client
	var redisOpt asynq.RedisClientOpt
	if cfg.Redis.URL != "" {
		opt, err := redis.ParseURL(cfg.Redis.URL)
		if err != nil {
			log.Error("failed to parse redis URL", slog.String("error", err.Error()))
			os.Exit(1)
		}
		redisClient = redis.NewClient(opt)
		redisOpt = asynq.RedisClientOpt{Addr: opt.Addr, Password: opt.Password, DB: opt.DB}
	} else {
		redisClient = redis.NewClient(&redis.Options{
			Addr:     cfg.Redis.Addr,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		})
		redisOpt = asynq.RedisClientOpt{
			Addr:     cfg.Redis.Addr,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		}
	}
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Warn("redis not available, continuing without it", slog.String("error", err.Error()))
	} else {
		log.Info("connected to redis")
	}

	// 3. Build external adapters
	tokenSvc := token.New(
		cfg.JWT.AccessSecret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.AccessTTL,
		cfg.JWT.RefreshTTL,
	)
	cacheSvc := cache.New(redisClient)
	emailSvc := email.New(cfg.Email.APIKey, cfg.Email.From)
	queueClient := queue.New(redisOpt)

	_, cipherErr := cipher.New(cfg.Cipher.Key)
	if cipherErr != nil {
		log.Warn("cipher key issue, using fallback", slog.String("error", cipherErr.Error()))
	}

	// 4. Build repositories
	userRepo := postgres.NewUserRepo(db)
	workspaceRepo := postgres.NewWorkspaceRepo(db)
	workspaceMemberRepo := postgres.NewWorkspaceMemberRepo(db)
	teamRepo := postgres.NewTeamRepo(db)
	teamMemberRepo := postgres.NewTeamMemberRepo(db)
	projectRepo := postgres.NewProjectRepo(db)
	projectMemberRepo := postgres.NewProjectMemberRepo(db)
	cycleRepo := postgres.NewCycleRepo(db)
	cycleIssueRepo := postgres.NewCycleIssueRepo(db)
	milestoneRepo := postgres.NewMilestoneRepo(db)
	labelRepo := postgres.NewLabelRepo(db)
	issueRepo := postgres.NewIssueRepo(db)
	issueLabelRepo := postgres.NewIssueLabelRepo(db)
	issueRelRepo := postgres.NewIssueRelationRepo(db)
	commentRepo := postgres.NewCommentRepo(db)
	notifRepo := postgres.NewNotificationRepo(db)
	inviteRepo := postgres.NewInviteRepo(db)

	// 5. Build use case services
	notifSvc := notification.New(notifRepo)
	authSvc := auth.New(userRepo, tokenSvc, cacheSvc, emailSvc, cfg.App.BaseURL, cfg.JWT.RefreshTTL)
	workspaceSvc := workspace.New(workspaceRepo, workspaceMemberRepo)
	teamSvc := team.New(teamRepo, teamMemberRepo)
	projectSvc := project.New(projectRepo, projectMemberRepo)
	cycleSvc := cycle.New(cycleRepo, cycleIssueRepo)
	milestoneSvc := milestone.New(milestoneRepo)
	labelSvc := label.New(labelRepo)
	issueSvc := issue.New(issueRepo, issueLabelRepo, issueRelRepo, cycleIssueRepo, cycleRepo, notifSvc, queueClient)
	commentSvc := comment.New(commentRepo, issueRepo, notifSvc, queueClient)
	userSvc := useruc.New(userRepo)
	inviteSvc := invite.New(inviteRepo, workspaceMemberRepo, workspaceRepo, emailSvc, cfg.App.BaseURL)

	// 6. Build HTTP handlers
	handlers := &deliveryhttp.Handlers{
		Auth:         handler.NewAuthHandler(authSvc),
		Workspace:    handler.NewWorkspaceHandler(workspaceSvc),
		Team:         handler.NewTeamHandler(teamSvc),
		Project:      handler.NewProjectHandler(projectSvc),
		Cycle:        handler.NewCycleHandler(cycleSvc),
		Milestone:    handler.NewMilestoneHandler(milestoneSvc),
		Label:        handler.NewLabelHandler(labelSvc),
		Issue:        handler.NewIssueHandler(issueSvc),
		Comment:      handler.NewCommentHandler(commentSvc),
		Notification: handler.NewNotificationHandler(notifSvc),
		User:         handler.NewUserHandler(userSvc),
		Invite:       handler.NewInviteHandler(inviteSvc),
	}

	// 7. Build router
	router := deliveryhttp.NewRouter(handlers, tokenSvc, log)

	// 8. Start worker (background)
	w := worker.New(redisOpt, cfg.Asynq.Concurrency, log)
	go func() {
		if err := w.Start(); err != nil {
			log.Error("worker stopped", slog.String("error", err.Error()))
		}
	}()
	defer w.Stop()

	// 9. Start HTTP server
	srv := deliveryhttp.NewServer(":"+cfg.App.Port, router, log)
	if err := srv.Start(); err != nil {
		log.Error("server stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
