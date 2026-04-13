package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/avalarin/vibify/internal/email"
	"github.com/avalarin/vibify/internal/model"
	"github.com/avalarin/vibify/internal/repository"
)

// InviteService handles invite-based user registration.
type InviteService struct {
	inviteRepo *repository.InviteRepo
	codeRepo   *repository.AuthCodeRepo
	userRepo   *repository.UserRepo
	emailSvc   email.Service
}

// NewInviteService creates a new InviteService.
func NewInviteService(
	inviteRepo *repository.InviteRepo,
	codeRepo *repository.AuthCodeRepo,
	userRepo *repository.UserRepo,
	emailSvc email.Service,
) *InviteService {
	return &InviteService{
		inviteRepo: inviteRepo,
		codeRepo:   codeRepo,
		userRepo:   userRepo,
		emailSvc:   emailSvc,
	}
}

// ValidateToken checks that the invite token exists and has not been used.
func (s *InviteService) ValidateToken(ctx context.Context, token uuid.UUID) error {
	if _, err := s.inviteRepo.FindUnused(ctx, token); err != nil {
		return fmt.Errorf("invite not found or already used")
	}
	return nil
}

// Create generates a new invite token for the given user.
func (s *InviteService) Create(ctx context.Context, createdBy uuid.UUID) (*model.Invite, error) {
	inv, err := s.inviteRepo.Create(ctx, createdBy)
	if err != nil {
		return nil, fmt.Errorf("create invite: %w", err)
	}
	return inv, nil
}

// RequestRegisterCode validates the invite and sends a registration code to the given email.
func (s *InviteService) RequestRegisterCode(ctx context.Context, token uuid.UUID, toEmail string) error {
	if _, err := s.inviteRepo.FindUnused(ctx, token); err != nil {
		return fmt.Errorf("invite not found or already used")
	}

	if _, err := s.userRepo.FindByEmail(ctx, toEmail); err == nil {
		return fmt.Errorf("email already registered")
	}

	code := generateCode()
	expiresAt := time.Now().Add(15 * time.Minute)

	if err := s.codeRepo.Create(ctx, toEmail, code, expiresAt); err != nil {
		return fmt.Errorf("store register code: %w", err)
	}

	if err := s.emailSvc.SendCode(ctx, toEmail, code); err != nil {
		return fmt.Errorf("send register code: %w", err)
	}

	return nil
}

// VerifyAndRegister verifies the code, atomically claims the invite, and creates the user.
// The invite is claimed with an atomic UPDATE (WHERE used_at IS NULL) so concurrent requests
// with the same token cannot both succeed.
func (s *InviteService) VerifyAndRegister(ctx context.Context, token uuid.UUID, addr, code string) (*model.User, error) {
	ac, err := s.codeRepo.FindValid(ctx, addr, code)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired code")
	}

	if err := s.codeRepo.MarkUsed(ctx, ac.ID); err != nil {
		return nil, fmt.Errorf("mark code used: %w", err)
	}

	// Atomically claim the invite — returns an error if already used by a concurrent request.
	if err := s.inviteRepo.ClaimInvite(ctx, token); err != nil {
		return nil, fmt.Errorf("invite not found or already used")
	}

	user, err := s.userRepo.Create(ctx, addr)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
