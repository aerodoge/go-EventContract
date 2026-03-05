package service

import (
	"context"
	"testing"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository implements repository.UserRepository for testing
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByWalletAddress(ctx context.Context, address string) (*model.User, error) {
	args := m.Called(ctx, address)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetUserByReferrerCode(ctx context.Context, code string) (*model.User, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetUsersByReferrerID(ctx context.Context, referrerID int64) ([]*model.User, error) {
	args := m.Called(ctx, referrerID)
	return args.Get(0).([]*model.User), args.Error(1)
}

func (m *MockUserRepository) CreateUser(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) UpdateUser(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) UpdateUserLevel(ctx context.Context, id int64, level int) error {
	args := m.Called(ctx, id, level)
	return args.Error(0)
}

// MockUserCache implements cache.UserCache for testing
type MockUserCache struct {
	mock.Mock
}

func (m *MockUserCache) Get(ctx context.Context, id int64) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserCache) GetByWalletAddress(ctx context.Context, address string) (*model.User, error) {
	args := m.Called(ctx, address)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserCache) Set(ctx context.Context, id int64, user *model.User) error {
	args := m.Called(ctx, id, user)
	return args.Error(0)
}

func (m *MockUserCache) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestUserService_GetUserByID(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockCache := new(MockUserCache)
	userService := NewUserService(mockRepo, mockCache)

	testUser := &model.User{
		ID:            1,
		WalletAddress: "0x123",
		UserLevel:     1,
		CreatedAt:     time.Now(),
	}

	mockCache.On("Get", context.Background(), int64(1)).Return(nil, assert.AnError)
	mockRepo.On("GetUserByID", context.Background(), int64(1)).Return(testUser, nil)
	mockCache.On("Set", context.Background(), int64(1), testUser).Return(nil)

	user, err := userService.GetUserByID(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, testUser, user)
	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateUserLevel(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockCache := new(MockUserCache)
	userService := NewUserService(mockRepo, mockCache)

	testUser := &model.User{ID: 1, UserLevel: 2}

	mockRepo.On("UpdateUserLevel", context.Background(), int64(1), 2).Return(nil)
	mockRepo.On("GetUserByID", context.Background(), int64(1)).Return(testUser, nil)
	mockCache.On("Set", context.Background(), int64(1), testUser).Return(nil)

	err := userService.UpdateUserLevel(context.Background(), 1, 2)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
