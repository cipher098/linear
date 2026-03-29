package handler

// swagger_types.go imports entity so that every handler file in this package
// can reference entity types in swagger annotations. The type aliases below
// are used as annotation targets; swag resolves them to the underlying types.

import (
	"github.com/gothi/linear/src/internal/domain/entity"
)

// Swagger response aliases — referenced in @Success/@Failure annotations.
type (
	SwagUser            = entity.User
	SwagWorkspace       = entity.Workspace
	SwagWorkspaceMember = entity.WorkspaceMember
	SwagTeam            = entity.Team
	SwagTeamMember      = entity.TeamMember
	SwagProject         = entity.Project
	SwagProjectMember   = entity.ProjectMember
	SwagCycle           = entity.Cycle
	SwagMilestone       = entity.Milestone
	SwagLabel           = entity.Label
	SwagIssue           = entity.Issue
	SwagIssueRelation   = entity.IssueRelation
	SwagComment         = entity.Comment
	SwagNotification    = entity.Notification
	SwagInvite          = entity.Invite
)
