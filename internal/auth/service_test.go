package auth_test

import (
	"context"
	"log/slog"
	"olimotracker/internal/auth"
	"olimotracker/internal/auth/auth_mocks"
	"olimotracker/pkg/jwttoken"
	"olimotracker/pkg/logger"

	"github.com/google/uuid"
	"github.com/ozontech/testo"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type AuthSuite struct {
	ctx  context.Context
	repo *auth_mocks.MockRepository
	l    *slog.Logger
	jwt  *jwttoken.TokenGenerator
}

func (s *AuthSuite) BeforeEach(t *testo.T) {
	s.ctx = context.Background()
	s.repo = auth_mocks.NewMockRepository(t)
	s.l = logger.New("dev")
	s.jwt = jwttoken.NewTokenGenerator("super_secret", 1)
}

func (s *AuthSuite) TestRegistrationSucsess(t *testo.T) {
	service := auth.NewService(s.repo, s.l, s.jwt)

	req := auth.RegisterRequest{
		Username: "test",
		Email:    "test@test.com",
		Password: "12345678",
	}

	userID := uuid.New()

	s.repo.EXPECT().
		CreateUser(s.ctx, mock.Anything).
		Return(&userID, nil)

	res, err := service.Register(s.ctx, req)

	require.NoError(t, err)
	require.NotEmpty(t, res)
}
