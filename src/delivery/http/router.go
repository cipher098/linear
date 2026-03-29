package http

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	appmiddleware "github.com/gothi/linear/src/delivery/http/middleware"
	"github.com/gothi/linear/src/delivery/http/handler"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Handlers bundles all HTTP handlers.
type Handlers struct {
	Auth         *handler.AuthHandler
	Workspace    *handler.WorkspaceHandler
	Team         *handler.TeamHandler
	Project      *handler.ProjectHandler
	Cycle        *handler.CycleHandler
	Milestone    *handler.MilestoneHandler
	Label        *handler.LabelHandler
	Issue        *handler.IssueHandler
	Comment      *handler.CommentHandler
	Notification *handler.NotificationHandler
	User         *handler.UserHandler
	Invite       *handler.InviteHandler
}

// NewRouter builds the chi router with all routes.
func NewRouter(h *Handlers, tokenSvc port.TokenService, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(appmiddleware.Recover(logger))
	r.Use(appmiddleware.Logger(logger))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Token-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	auth := appmiddleware.Auth(tokenSvc)

	// Swagger UI
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	r.Route("/api/v1", func(r chi.Router) {
		// Auth routes (public)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", h.Auth.Register)
			r.Post("/login", h.Auth.Login)
			r.Post("/refresh", h.Auth.Refresh)
			r.Post("/forgot-password", h.Auth.ForgotPassword)
			r.Post("/reset-password", h.Auth.ResetPassword)
			r.With(auth).Post("/logout", h.Auth.Logout)
		})

		// Invite token lookup (public)
		r.Get("/invites/{token}", h.Invite.GetByToken)
		r.With(auth).Post("/invites/{token}/accept", h.Invite.Accept)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(auth)

			// User
			r.Get("/me", h.User.GetMe)
			r.Put("/me", h.User.UpdateMe)
			r.Get("/users/{uid}", h.User.GetByID)

			// Workspace
			r.Get("/workspaces", h.Workspace.List)
			r.Post("/workspaces", h.Workspace.Create)
			r.Get("/workspaces/{wid}", h.Workspace.GetByID)
			r.Put("/workspaces/{wid}", h.Workspace.Update)
			r.Delete("/workspaces/{wid}", h.Workspace.Delete)
			r.Get("/workspaces/{wid}/members", h.Workspace.ListMembers)
			r.Delete("/workspaces/{wid}/members/{uid}", h.Workspace.RemoveMember)
			r.Put("/workspaces/{wid}/members/{uid}/role", h.Workspace.UpdateMemberRole)
			r.Post("/workspaces/{wid}/invites", h.Invite.Create)

			// Teams
			r.Get("/workspaces/{wid}/teams", h.Team.List)
			r.Post("/workspaces/{wid}/teams", h.Team.Create)
			r.Get("/workspaces/{wid}/teams/{tid}", h.Team.GetByID)
			r.Put("/workspaces/{wid}/teams/{tid}", h.Team.Update)
			r.Delete("/workspaces/{wid}/teams/{tid}", h.Team.Delete)
			r.Get("/workspaces/{wid}/teams/{tid}/members", h.Team.ListMembers)
			r.Post("/workspaces/{wid}/teams/{tid}/members", h.Team.AddMember)
			r.Delete("/workspaces/{wid}/teams/{tid}/members/{uid}", h.Team.RemoveMember)

			// Projects
			r.Get("/workspaces/{wid}/projects", h.Project.List)
			r.Post("/workspaces/{wid}/projects", h.Project.Create)
			r.Get("/projects/{pid}", h.Project.GetByID)
			r.Put("/projects/{pid}", h.Project.Update)
			r.Delete("/projects/{pid}", h.Project.Delete)
			r.Get("/projects/{pid}/members", h.Project.ListMembers)
			r.Post("/projects/{pid}/members", h.Project.AddMember)
			r.Delete("/projects/{pid}/members/{uid}", h.Project.RemoveMember)

			// Milestones
			r.Get("/projects/{pid}/milestones", h.Milestone.List)
			r.Post("/projects/{pid}/milestones", h.Milestone.Create)
			r.Get("/milestones/{mid}", h.Milestone.GetByID)
			r.Put("/milestones/{mid}", h.Milestone.Update)
			r.Delete("/milestones/{mid}", h.Milestone.Delete)

			// Cycles
			r.Get("/teams/{tid}/cycles", h.Cycle.List)
			r.Post("/teams/{tid}/cycles", h.Cycle.Create)
			r.Get("/teams/{tid}/cycles/{cid}", h.Cycle.GetByID)
			r.Put("/teams/{tid}/cycles/{cid}", h.Cycle.Update)
			r.Delete("/teams/{tid}/cycles/{cid}", h.Cycle.Delete)
			r.Post("/cycles/{cid}/issues", h.Cycle.AddIssue)
			r.Delete("/cycles/{cid}/issues/{iid}", h.Cycle.RemoveIssue)

			// Labels
			r.Get("/workspaces/{wid}/labels", h.Label.List)
			r.Post("/workspaces/{wid}/labels", h.Label.Create)
			r.Put("/labels/{lid}", h.Label.Update)
			r.Delete("/labels/{lid}", h.Label.Delete)

			// Issues
			r.Get("/teams/{tid}/issues", h.Issue.List)
			r.Post("/teams/{tid}/issues", h.Issue.Create)
			r.Get("/issues/{iid}", h.Issue.GetByID)
			r.Put("/issues/{iid}", h.Issue.Update)
			r.Delete("/issues/{iid}", h.Issue.Delete)
			r.Post("/issues/{iid}/assign", h.Issue.Assign)
			r.Post("/issues/{iid}/labels", h.Issue.AddLabel)
			r.Delete("/issues/{iid}/labels/{lid}", h.Issue.RemoveLabel)
			r.Post("/issues/{iid}/relations", h.Issue.AddRelation)
			r.Get("/issues/{iid}/sub-issues", h.Issue.ListSubIssues)

			// Comments
			r.Get("/issues/{iid}/comments", h.Comment.List)
			r.Post("/issues/{iid}/comments", h.Comment.Create)
			r.Put("/comments/{cid}", h.Comment.Update)
			r.Delete("/comments/{cid}", h.Comment.Delete)

			// Notifications
			r.Get("/notifications", h.Notification.List)
			r.Put("/notifications/read-all", h.Notification.MarkAllRead)
			r.Put("/notifications/{nid}/read", h.Notification.MarkRead)
		})
	})

	return r
}
