package issue

import (
	"context"
	"fmt"
	"time"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.IssueService.
type Service struct {
	issueRepo        port.IssueRepository
	issueLabelRepo   port.IssueLabelRepository
	issueRelRepo     port.IssueRelationRepository
	cycleIssueRepo   port.CycleIssueRepository
	cycleRepo        port.CycleRepository
	notifSvc         port.NotificationService
	queue            port.JobQueue
}

func New(
	issueRepo port.IssueRepository,
	issueLabelRepo port.IssueLabelRepository,
	issueRelRepo port.IssueRelationRepository,
	cycleIssueRepo port.CycleIssueRepository,
	cycleRepo port.CycleRepository,
	notifSvc port.NotificationService,
	queue port.JobQueue,
) *Service {
	return &Service{
		issueRepo:      issueRepo,
		issueLabelRepo: issueLabelRepo,
		issueRelRepo:   issueRelRepo,
		cycleIssueRepo: cycleIssueRepo,
		cycleRepo:      cycleRepo,
		notifSvc:       notifSvc,
		queue:          queue,
	}
}

func (s *Service) Create(ctx context.Context, teamID, creatorID string, input port.CreateIssueInput) (*entity.Issue, error) {
	status := input.Status
	if status == "" {
		status = entity.IssueStatusBacklog
	}

	i := &entity.Issue{
		TeamID:      teamID,
		ProjectID:   input.ProjectID,
		MilestoneID: input.MilestoneID,
		ParentID:    input.ParentID,
		Title:       input.Title,
		Description: input.Description,
		Status:      status,
		Priority:    input.Priority,
		AssigneeID:  input.AssigneeID,
		CreatorID:   creatorID,
		Estimate:    input.Estimate,
	}

	if input.DueDate != nil && *input.DueDate != "" {
		t, err := time.Parse("2006-01-02", *input.DueDate)
		if err != nil {
			return nil, fmt.Errorf("issue.create parse due_date: %w", err)
		}
		i.DueDate = &t
	}

	if err := s.issueRepo.Create(ctx, i); err != nil {
		return nil, err
	}

	// add labels
	for _, lid := range input.LabelIDs {
		_ = s.issueLabelRepo.Add(ctx, &entity.IssueLabel{IssueID: i.ID, LabelID: lid})
	}

	// notify assignee if set
	if i.AssigneeID != nil && *i.AssigneeID != creatorID {
		notif := &entity.Notification{
			UserID:  *i.AssigneeID,
			ActorID: creatorID,
			Type:    entity.NotificationIssueAssigned,
			IssueID: &i.ID,
		}
		_ = s.notifSvc.Create(ctx, notif)
		_ = s.queue.Enqueue(ctx, "TypeNotifyIssueAssigned", map[string]string{"issue_id": i.ID, "assignee_id": *i.AssigneeID})
	}

	return i, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.Issue, error) {
	return s.issueRepo.GetByID(ctx, id)
}

func (s *Service) ListByTeam(ctx context.Context, teamID string, filter port.IssueFilter) ([]*entity.Issue, int, error) {
	return s.issueRepo.ListByTeam(ctx, teamID, filter)
}

func (s *Service) Update(ctx context.Context, id, actorID string, input port.UpdateIssueInput) (*entity.Issue, error) {
	i, err := s.issueRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	prevStatus := i.Status
	prevAssignee := i.AssigneeID

	if input.Title != "" {
		i.Title = input.Title
	}
	if input.Description != "" {
		i.Description = input.Description
	}
	if input.Status != "" {
		i.Status = input.Status
	}
	if input.Priority != 0 || i.Priority != input.Priority {
		i.Priority = input.Priority
	}
	if input.AssigneeID != nil {
		i.AssigneeID = input.AssigneeID
	}
	if input.ProjectID != nil {
		i.ProjectID = input.ProjectID
	}
	if input.MilestoneID != nil {
		i.MilestoneID = input.MilestoneID
	}
	if input.Estimate != nil {
		i.Estimate = input.Estimate
	}
	if input.DueDate != nil {
		if *input.DueDate == "" {
			i.DueDate = nil
		} else {
			t, err := time.Parse("2006-01-02", *input.DueDate)
			if err != nil {
				return nil, fmt.Errorf("issue.update parse due_date: %w", err)
			}
			i.DueDate = &t
		}
	}

	if err := s.issueRepo.Update(ctx, i); err != nil {
		return nil, err
	}

	// notify on status change
	if input.Status != "" && i.Status != prevStatus {
		if i.AssigneeID != nil {
			notif := &entity.Notification{
				UserID:  *i.AssigneeID,
				ActorID: actorID,
				Type:    entity.NotificationIssueStatusChanged,
				IssueID: &i.ID,
			}
			_ = s.notifSvc.Create(ctx, notif)
		}
		// update cycle progress if done/cancelled
		if i.Status == entity.IssueStatusDone || i.Status == entity.IssueStatusCancelled {
			_ = s.updateCycleProgress(ctx, i.ID)
		}
	}

	// notify on new assignee
	if input.AssigneeID != nil {
		newAssignee := *input.AssigneeID
		wasUnassigned := prevAssignee == nil
		changedAssignee := !wasUnassigned && *prevAssignee != newAssignee
		if (wasUnassigned || changedAssignee) && newAssignee != actorID {
			notif := &entity.Notification{
				UserID:  newAssignee,
				ActorID: actorID,
				Type:    entity.NotificationIssueAssigned,
				IssueID: &i.ID,
			}
			_ = s.notifSvc.Create(ctx, notif)
			_ = s.queue.Enqueue(ctx, "TypeNotifyIssueAssigned", map[string]string{"issue_id": i.ID, "assignee_id": newAssignee})
		}
	}

	return i, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.issueRepo.Delete(ctx, id)
}

func (s *Service) Assign(ctx context.Context, issueID, assigneeID, actorID string) error {
	i, err := s.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return err
	}
	i.AssigneeID = &assigneeID
	if err := s.issueRepo.Update(ctx, i); err != nil {
		return err
	}

	if assigneeID != actorID {
		notif := &entity.Notification{
			UserID:  assigneeID,
			ActorID: actorID,
			Type:    entity.NotificationIssueAssigned,
			IssueID: &issueID,
		}
		_ = s.notifSvc.Create(ctx, notif)
		_ = s.queue.Enqueue(ctx, "TypeNotifyIssueAssigned", map[string]string{"issue_id": issueID, "assignee_id": assigneeID})
	}
	return nil
}

func (s *Service) AddLabel(ctx context.Context, issueID, labelID string) error {
	return s.issueLabelRepo.Add(ctx, &entity.IssueLabel{IssueID: issueID, LabelID: labelID})
}

func (s *Service) RemoveLabel(ctx context.Context, issueID, labelID string) error {
	return s.issueLabelRepo.Remove(ctx, issueID, labelID)
}

func (s *Service) AddRelation(ctx context.Context, issueID, relatedIssueID string, relType entity.IssueRelationType) (*entity.IssueRelation, error) {
	if issueID == relatedIssueID {
		return nil, apperror.New(apperror.ErrBadRequest, "issue cannot relate to itself")
	}
	rel := &entity.IssueRelation{
		IssueID:        issueID,
		RelatedIssueID: relatedIssueID,
		Type:           relType,
	}
	if err := s.issueRelRepo.Create(ctx, rel); err != nil {
		return nil, err
	}
	return rel, nil
}

func (s *Service) ListSubIssues(ctx context.Context, parentID string) ([]*entity.Issue, error) {
	return s.issueRepo.ListSubIssues(ctx, parentID)
}

func (s *Service) updateCycleProgress(ctx context.Context, issueID string) error {
	cycles, err := s.cycleIssueRepo.ListActiveCyclesForIssue(ctx, issueID)
	if err != nil {
		return err
	}
	for _, ci := range cycles {
		_ = ci // cycle progress update would go here; for now just track
	}
	return nil
}
