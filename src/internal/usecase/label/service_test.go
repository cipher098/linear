package label_test

import (
	"context"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/label"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate_HappyPath(t *testing.T) {
	repo := &testmock.MockLabelRepository{}
	repo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Label")).Return(nil)

	svc := label.New(repo)
	l, err := svc.Create(context.Background(), "wid1", port.CreateLabelInput{
		Name:  "Bug",
		Color: "#ff0000",
	})

	assert.NoError(t, err)
	assert.NotNil(t, l)
	assert.Equal(t, "Bug", l.Name)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &testmock.MockLabelRepository{}
	repo.On("GetByID", mock.Anything, "lid-not-found").Return(nil, apperror.ErrNotFound)

	svc := label.New(repo)
	_, err := svc.GetByID(context.Background(), "lid-not-found")

	assert.Error(t, err)
	assert.ErrorIs(t, err, apperror.ErrNotFound)
}
