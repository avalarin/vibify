package service

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/avalarin/vibify/internal/email"
	"github.com/avalarin/vibify/internal/model"
	"github.com/avalarin/vibify/internal/repository"
)

// AuthService handles email magic-code authentication.
type AuthService struct {
	userRepo   *repository.UserRepo
	codeRepo   *repository.AuthCodeRepo
	emailSvc   email.Service
	adminEmail string
}

// NewAuthService creates a new AuthService.
func NewAuthService(
	userRepo *repository.UserRepo,
	codeRepo *repository.AuthCodeRepo,
	emailSvc email.Service,
	adminEmail string,
) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		codeRepo:   codeRepo,
		emailSvc:   emailSvc,
		adminEmail: adminEmail,
	}
}

// RequestCode generates and emails a 6-digit code if the email is known (or is the admin).
// Always returns nil to prevent email enumeration — callers should return 200 regardless.
func (s *AuthService) RequestCode(ctx context.Context, addr string) error {
	isAdmin := addr == s.adminEmail
	if !isAdmin {
		_, err := s.userRepo.FindByEmail(ctx, addr)
		if err != nil {
			// Unknown email — return nil silently (no enumeration).
			return nil
		}
	}

	code := generateCode()
	expiresAt := time.Now().Add(15 * time.Minute)

	if err := s.codeRepo.Create(ctx, addr, code, expiresAt); err != nil {
		return fmt.Errorf("store auth code: %w", err)
	}

	if err := s.emailSvc.SendCode(ctx, addr, code); err != nil {
		return fmt.Errorf("send auth code: %w", err)
	}

	return nil
}

// VerifyCode checks the code, marks it used, and returns the authenticated user.
// For the admin email, the user is auto-created on first login.
func (s *AuthService) VerifyCode(ctx context.Context, addr, code string) (*model.User, error) {
	ac, err := s.codeRepo.FindValid(ctx, addr, code)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired code")
	}

	if err := s.codeRepo.MarkUsed(ctx, ac.ID); err != nil {
		return nil, fmt.Errorf("mark code used: %w", err)
	}

	user, err := s.userRepo.FindByEmail(ctx, addr)
	if err != nil {
		// Auto-create admin user on first login.
		if addr == s.adminEmail {
			user, err = s.userRepo.Create(ctx, addr)
			if err != nil {
				return nil, fmt.Errorf("create admin user: %w", err)
			}
			return user, nil
		}
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

// generateCode returns a random 6-digit string (with leading zeros if needed).
func generateCode() string {
	n := rand.IntN(1_000_000)
	return fmt.Sprintf("%06d", n)
}
