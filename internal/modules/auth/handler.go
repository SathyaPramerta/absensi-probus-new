package auth

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/middleware"
	"github.com/probus/absensi-probus-v2/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type staffLoginRequest struct {
	Email string `json:"email" binding:"required,email"`
	PIN   string `json:"pin" binding:"required,len=6,numeric"`
}

type adminLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type updatePINRequest struct {
	CurrentPIN string `json:"current_pin" binding:"required,len=6,numeric"`
	NewPIN     string `json:"new_pin" binding:"required,len=6,numeric,nefield=CurrentPIN"`
}

type updatePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6,nefield=CurrentPassword"`
}

func (h *Handler) LoginStaff(c *gin.Context) {
	var req staffLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format email atau PIN (6 digit angka) tidak valid.", err.Error())
		return
	}

	res, err := h.service.LoginStaff(c.Request.Context(), req.Email, req.PIN)
	if err != nil {
		switch {
		case errors.Is(err, ErrInactiveUser):
			response.Forbidden(c, err.Error())
		case errors.Is(err, ErrInvalidCredentials):
			response.Unauthorized(c, err.Error())
		default:
			response.InternalError(c, "Gagal memproses login staf", nil)
		}
		return
	}

	response.OK(c, "Login staf berhasil", res)
}

func (h *Handler) LoginAdmin(c *gin.Context) {
	var req adminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Email dan password wajib diisi dengan format yang benar.", err.Error())
		return
	}

	res, err := h.service.LoginAdmin(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			response.Unauthorized(c, err.Error())
			return
		}
		response.InternalError(c, "Gagal memproses login admin", nil)
		return
	}

	response.OK(c, "Login admin berhasil", res)
}

func (h *Handler) Me(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)

	profile, err := h.service.GetProfile(c.Request.Context(), userID, role)
	if err != nil {
		switch {
		case errors.Is(err, ErrInactiveUser):
			response.Forbidden(c, err.Error())
		case errors.Is(err, ErrNotFound):
			response.NotFound(c, "Akun tidak ditemukan")
		default:
			response.InternalError(c, "Gagal memuat profil", nil)
		}
		return
	}

	response.OK(c, "Profil berhasil dimuat", profile)
}

func (h *Handler) UpdateStaffPIN(c *gin.Context) {
	var req updatePINRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "PIN harus 6 digit angka dan berbeda dengan PIN saat ini.", err.Error())
		return
	}

	userID := c.GetUint(middleware.ContextUserID)
	if err := h.service.UpdateStaffPIN(c.Request.Context(), userID, req.CurrentPIN, req.NewPIN); err != nil {
		if errors.Is(err, ErrWrongCurrentSecret) {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.InternalError(c, "Gagal memperbarui PIN", nil)
		return
	}

	response.OK(c, "PIN akun Anda berhasil diperbarui", nil)
}

func (h *Handler) UpdateAdminPassword(c *gin.Context) {
	var req updatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Password baru minimal 6 karakter dan berbeda dengan password saat ini.", err.Error())
		return
	}

	adminID := c.GetUint(middleware.ContextUserID)
	if err := h.service.UpdateAdminPassword(c.Request.Context(), adminID, req.CurrentPassword, req.NewPassword); err != nil {
		if errors.Is(err, ErrWrongCurrentSecret) {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.InternalError(c, "Gagal memperbarui password admin", nil)
		return
	}

	response.OK(c, "Password admin berhasil diperbarui", nil)
}
