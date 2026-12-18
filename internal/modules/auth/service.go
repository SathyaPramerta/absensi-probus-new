package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/probus/absensi-probus-v2/pkg/utils"
)

var (
	ErrInvalidCredentials = errors.New("email atau kredensial yang Anda masukkan salah")
	ErrInactiveUser       = errors.New("akun Anda telah dinonaktifkan, silakan hubungi administrator")
	ErrWrongCurrentSecret = errors.New("PIN atau password saat ini salah")
)

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	User        any    `json:"user"`
}

type StaffProfileDTO struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Role       string `json:"role"`
	IsLeader   bool   `json:"is_leader"`
	IsActive   bool   `json:"is_active"`
	Department string `json:"department"`
	Position   string `json:"position"`
}

type AdminProfileDTO struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type Service struct {
	repo         *Repository
	tokenService *utils.TokenService
}

func NewService(repo *Repository, tokenService *utils.TokenService) *Service {
	return &Service{
		repo:         repo,
		tokenService: tokenService,
	}
}

func (s *Service) LoginStaff(ctx context.Context, email, pin string) (*LoginResponse, error) {
	user, err := s.repo.FindStaffByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, ErrInactiveUser
	}

	if !utils.CheckPasswordHash(pin, user.PIN) {
		return nil, ErrInvalidCredentials
	}

	isLeader := user.Position != nil && user.Position.IsLeader.Bool()
	token, err := s.tokenService.GenerateToken(user.ID, user.Email, user.Name, "staff", isLeader, nil)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		User:        toStaffProfileDTO(user),
	}, nil
}

func (s *Service) LoginAdmin(ctx context.Context, email, password string) (*LoginResponse, error) {
	admin, err := s.repo.FindAdminByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !utils.CheckPasswordHash(password, admin.Password) {
		return nil, ErrInvalidCredentials
	}

	token, err := s.tokenService.GenerateToken(admin.ID, admin.Email, admin.Name, "admin", false, nil)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		User: AdminProfileDTO{
			ID:    admin.ID,
			Name:  admin.Name,
			Email: admin.Email,
			Role:  "admin",
		},
	}, nil
}

func (s *Service) GetProfile(ctx context.Context, userID uint, role string) (any, error) {
	if role == "admin" {
		admin, err := s.repo.FindAdminByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		return AdminProfileDTO{
			ID:    admin.ID,
			Name:  admin.Name,
			Email: admin.Email,
			Role:  "admin",
		}, nil
	}

	user, err := s.repo.FindStaffByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrInactiveUser
	}
	return toStaffProfileDTO(user), nil
}

func (s *Service) UpdateStaffPIN(ctx context.Context, userID uint, currentPIN, newPIN string) error {
	user, err := s.repo.FindStaffByID(ctx, userID)
	if err != nil {
		return err
	}
	if !utils.CheckPasswordHash(currentPIN, user.PIN) {
		return ErrWrongCurrentSecret
	}
	hashed, err := utils.HashPassword(newPIN)
	if err != nil {
		return err
	}
	return s.repo.UpdateStaffPIN(ctx, userID, hashed)
}

func (s *Service) UpdateAdminPassword(ctx context.Context, adminID uint, currentPassword, newPassword string) error {
	admin, err := s.repo.FindAdminByID(ctx, adminID)
	if err != nil {
		return err
	}
	if !utils.CheckPasswordHash(currentPassword, admin.Password) {
		return ErrWrongCurrentSecret
	}
	hashed, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.repo.UpdateAdminPassword(ctx, adminID, hashed)
}

func toStaffProfileDTO(user *StaffUser) StaffProfileDTO {
	deptName := ""
	if user.Department != nil {
		deptName = user.Department.Name
	}
	posName := ""
	isLeader := false
	if user.Position != nil {
		posName = user.Position.Name
		isLeader = user.Position.IsLeader.Bool()
	}

	return StaffProfileDTO{
		ID:         user.ID,
		Name:       user.Name,
		Email:      user.Email,
		Role:       "staff",
		IsLeader:   isLeader,
		IsActive:   user.IsActive.Bool(),
		Department: deptName,
		Position:   posName,
	}
}
