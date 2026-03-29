package cycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/cycle"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate_HappyPath(t *testing.T) {
	cycleRepo := &testmock.MockCycleRepository{}
	cycleIssueRepo := &testmock.MockCycleIssueRepository{}

	cycleRepo.On("HasOverlap", mock.Anything, "tid1", mock.Anything, mock.Anything, "").Return(false, nil)
	cycleRepo.On("NextNumber", mock.Anything, "tid1").Return(1, nil)
	cycleRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Cycle")).Return(nil)

	svc := cycle.New(cycleRepo, cycleIssueRepo)
	c, err := svc.Create(context.Background(), "tid1", port.CreateCycleInput{
		Name:      "Sprint 1",
		StartDate: "2025-01-01",
		EndDate:   "2025-01-14",
	})

	assert.NoError(t, err)
	assert.NotNil(t, c)
	assert.Equal(t, 1, c.Number)
}

func TestCreate_Overlap(t *testing.T) {
	cycleRepo := &testmock.MockCycleRepository{}
	cycleIssueRepo := &testmock.MockCycleIssueRepository{}

	cycleRepo.On("HasOverlap", mock.Anything, "tid1", mock.Anything, mock.Anything, "").Return(true, nil)

	svc := cycle.New(cycleRepo, cycleIssueRepo)
	_, err := svc.Create(context.Background(), "tid1", port.CreateCycleInput{
		Name:      "Sprint 2",
		StartDate: "2025-01-01",
		EndDate:   "2025-01-14",
	})

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrConflict))
}

func TestCreate_InvalidDates(t *testing.T) {
	cycleRepo := &testmock.MockCycleRepository{}
	cycleIssueRepo := &testmock.MockCycleIssueRepository{}

	svc := cycle.New(cycleRepo, cycleIssueRepo)
	_, err := svc.Create(context.Background(), "tid1", port.CreateCycleInput{
		Name:      "Sprint Bad",
		StartDate: "2025-01-14",
		EndDate:   "2025-01-01", // end before start
	})

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrBadRequest))
}
