package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/koneneru/auth/internal/config"
	"github.com/koneneru/auth/internal/model"
	"github.com/koneneru/auth/internal/service"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRespository struct {
	mock.Mock
}

func (m *MockRespository) CreateUser(ctx context.Context, user model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockRespository) GetUserByID(ctx context.Context, userID uint64) (model.User, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(model.User), args.Error(1)
}

func (m *MockRespository) GetUserByLoginOrEmail(ctx context.Context, loginOrEmail string) (model.User, error) {
	args := m.Called(ctx, loginOrEmail)
	return args.Get(0).(model.User), args.Error(1)
}

func (m *MockRespository) UpdateRefreshToken(ctx context.Context, token model.RefreshToken) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *MockRespository) GetRefreshToken(ctx context.Context, token string) (model.RefreshToken, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(model.RefreshToken), args.Error(1)
}

func (m *MockRespository) RevokeRefreshToken(ctx context.Context, token string) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *MockRespository) DeleteUser(ctx context.Context, uiserID uint64) error {
	args := m.Called(ctx, uiserID)
	return args.Error(0)
}

func TestAuthService_Register(t *testing.T) {
	logger := zerolog.New(nil)
	cfg := &config.Config{
		JwtSecret:             "test-secret",
		AccessTokenTTLMinutes: 60,
		RefreshTokenTTLDays:   30,
	}

	testCases := []struct {
		desc          string
		req           model.Register
		mockSetup     func(*MockRespository)
		expectedError string
	}{
		{
			desc: "successful registration",
			req: model.Register{
				Login:    "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(mr *MockRespository) {
				// Check login
				mr.On("GetUserByLoginOrEmail", mock.Anything, "testuser").
					Return(model.User{}, errors.New("user not found"))
				// Check email
				mr.On("GetUserByLoginOrEmail", mock.Anything, "test@example.com").
					Return(model.User{}, errors.New("user not found"))
				//Create user
				mr.On("CreateUser", mock.Anything, mock.AnythingOfType("model.User")).
					Return(nil)
			},
			expectedError: "",
		},
		{
			desc: "empty login",
			req: model.Register{
				Login:    "",
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup:     func(mr *MockRespository) {},
			expectedError: "login cannot be empty",
		},
		{
			desc: "empty email",
			req: model.Register{
				Login:    "testuser",
				Email:    "",
				Password: "password123",
			},
			mockSetup:     func(mr *MockRespository) {},
			expectedError: "email cannot be empty",
		},
		{
			desc: "empty password",
			req: model.Register{
				Login:    "testuser",
				Email:    "test@example.com",
				Password: "",
			},
			mockSetup:     func(mr *MockRespository) {},
			expectedError: "password cannot be empty",
		},
		{
			desc: "password too short",
			req: model.Register{
				Login:    "testuser",
				Email:    "test@example.com",
				Password: "123",
			},
			mockSetup:     func(mr *MockRespository) {},
			expectedError: "password must be at least 6 characters long",
		},
		{
			desc: "user with login already exists",
			req: model.Register{
				Login:    "existinguser",
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(mr *MockRespository) {
				mr.On("GetUserByLoginOrEmail", mock.Anything, "existinguser").
					Return(model.User{Login: "existinguser"}, nil)
			},
			expectedError: "user with login existinguser already exists",
		},
		{
			desc: "user with email already exists",
			req: model.Register{
				Login:    "testuser",
				Email:    "existing@example.com",
				Password: "password123",
			},
			mockSetup: func(mr *MockRespository) {
				mr.On("GetUserByLoginOrEmail", mock.Anything, "testuser").
					Return(model.User{}, errors.New("user not found"))
				mr.On("GetUserByLoginOrEmail", mock.Anything, "existing@example.com").
					Return(model.User{Email: "existing@example.com"}, nil)
			},
			expectedError: "user with email existing@example.com already exists",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			mockRepo := &MockRespository{}
			tC.mockSetup(mockRepo)

			service := service.New(mockRepo, cfg, &logger)
			err := service.Register(context.Background(), tC.req)

			if tC.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tC.expectedError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAuthService_RefreshTokenBehavior(t *testing.T) {
	logger := zerolog.New(nil)
	cfg := &config.Config{
		JwtSecret:             "test-secret",
		AccessTokenTTLMinutes: 60,
		RefreshTokenTTLDays:   30,
	}

	t.Run("revoke refresh token should mark as revoked", func(t *testing.T) {
		mockRepo := &MockRespository{}

		mockRepo.On("RevokeRefreshToken", mock.Anything, "test-token").
			Return(nil)

		service := service.New(mockRepo, cfg, &logger)

		err := service.Logout(context.Background(), "test-token")
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})
}
