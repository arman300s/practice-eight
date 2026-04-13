package service

import (
	"errors"
	"testing"

	"practice-8/repository"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestGetUserByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)
	user := &repository.User{ID: 1, Name: "Bakytzhan Agai"}

	mockRepo.EXPECT().GetUserByID(1).Return(user, nil)

	result, err := userService.GetUserByID(1)
	assert.NoError(t, err)
	assert.Equal(t, user, result)
}

func TestCreateUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)
	user := &repository.User{ID: 1, Name: "Bakytzhan Agai"}

	mockRepo.EXPECT().CreateUser(user).Return(nil)

	err := userService.CreateUser(user)
	assert.NoError(t, err)
}

func TestRegisterUser(t *testing.T) {
	t.Run("user already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		existing := &repository.User{ID: 10, Name: "Existing", Email: "user@example.com"}
		mockRepo.EXPECT().GetByEmail("user@example.com").Return(existing, nil)

		err := svc.RegisterUser(&repository.User{ID: 11, Name: "New"}, "user@example.com")
		assert.EqualError(t, err, "user with this email already exists")
	})

	t.Run("new user success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		user := &repository.User{ID: 2, Name: "New", Email: "new@example.com"}
		mockRepo.EXPECT().GetByEmail("new@example.com").Return(nil, nil)
		mockRepo.EXPECT().CreateUser(user).Return(nil)

		err := svc.RegisterUser(user, "new@example.com")
		assert.NoError(t, err)
	})

	t.Run("repository error on create", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		user := &repository.User{ID: 3, Name: "Fail", Email: "fail@example.com"}
		mockRepo.EXPECT().GetByEmail("fail@example.com").Return(nil, nil)
		mockRepo.EXPECT().CreateUser(user).Return(errors.New("db write failed"))

		err := svc.RegisterUser(user, "fail@example.com")
		assert.EqualError(t, err, "db write failed")
	})
}

func TestUpdateUserName(t *testing.T) {
	t.Run("empty name", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		err := svc.UpdateUserName(2, "")
		assert.EqualError(t, err, "name cannot be empty")
	})

	t.Run("user not found repo error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		mockRepo.EXPECT().GetUserByID(99).Return(nil, errors.New("not found"))

		err := svc.UpdateUserName(99, "Alice")
		assert.EqualError(t, err, "not found")
	})

	t.Run("successful update verifies name changed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		user := &repository.User{ID: 7, Name: "Old Name"}
		mockRepo.EXPECT().GetUserByID(7).Return(user, nil)
		mockRepo.EXPECT().UpdateUser(gomock.AssignableToTypeOf(&repository.User{})).DoAndReturn(func(updated *repository.User) error {
			assert.Equal(t, "New Name", updated.Name)
			return nil
		})

		err := svc.UpdateUserName(7, "New Name")
		assert.NoError(t, err)
	})

	t.Run("update user fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		user := &repository.User{ID: 8, Name: "Old"}
		mockRepo.EXPECT().GetUserByID(8).Return(user, nil)
		mockRepo.EXPECT().UpdateUser(gomock.AssignableToTypeOf(&repository.User{})).Return(errors.New("update failed"))

		err := svc.UpdateUserName(8, "Updated")
		assert.EqualError(t, err, "update failed")
	})
}

func TestDeleteUser(t *testing.T) {
	t.Run("attempt to delete admin", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		err := svc.DeleteUser(1)
		assert.EqualError(t, err, "it is not allowed to delete admin user")
	})

	t.Run("successful delete verifies repository call", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		mockRepo.EXPECT().DeleteUser(2).Return(nil)

		err := svc.DeleteUser(2)
		assert.NoError(t, err)
	})

	t.Run("repository error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := repository.NewMockUserRepository(ctrl)
		svc := NewUserService(mockRepo)

		mockRepo.EXPECT().DeleteUser(3).Return(errors.New("delete failed"))

		err := svc.DeleteUser(3)
		assert.EqualError(t, err, "delete failed")
	})
}

