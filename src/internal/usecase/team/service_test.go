package team_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/team"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate_HappyPath(t *testing.T) {
	teamRepo := &testmock.MockTeamRepository{}
	memberRepo := &testmock.MockTeamMemberRepository{}

	teamRepo.On("GetByIdentifier", mock.Anything, "wid1", "ENG").Return(nil, apperror.ErrNotFound)
	teamRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Team")).Return(nil)
	memberRepo.On("Add", mock.Anything, mock.AnythingOfType("*entity.TeamMember")).Return(nil)

	svc := team.New(teamRepo, memberRepo)
	tm, err := svc.Create(context.Background(), "wid1", "uid1", port.CreateTeamInput{
		Name:       "Engineering",
		Identifier: "ENG",
	})

	assert.NoError(t, err)
	assert.NotNil(t, tm)
	assert.Equal(t, "ENG", tm.Identifier)
}

func TestCreate_IdentifierConflict(t *testing.T) {
	teamRepo := &testmock.MockTeamRepository{}
	memberRepo := &testmock.MockTeamMemberRepository{}

	existing := &entity.Team{ID: "tid1", Identifier: "ENG"}
	teamRepo.On("GetByIdentifier", mock.Anything, "wid1", "ENG").Return(existing, nil)

	svc := team.New(teamRepo, memberRepo)
	_, err := svc.Create(context.Background(), "wid1", "uid1", port.CreateTeamInput{
		Name:       "Engineering",
		Identifier: "eng", // lowercase, should be normalized
	})

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrConflict))
}

func TestAddMember(t *testing.T) {
	teamRepo := &testmock.MockTeamRepository{}
	memberRepo := &testmock.MockTeamMemberRepository{}

	memberRepo.On("Add", mock.Anything, mock.AnythingOfType("*entity.TeamMember")).Return(nil)

	svc := team.New(teamRepo, memberRepo)
	err := svc.AddMember(context.Background(), "tid1", "uid1", entity.TeamRoleMember)
	assert.NoError(t, err)
}
