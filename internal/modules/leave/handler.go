package leave

import (
	"errors"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/middleware"
	"github.com/probus/absensi-probus-v2/pkg/response"
	"github.com/probus/absensi-probus-v2/pkg/utils"
)

type Handler struct {
	service  *Service
	uploader *utils.Uploader
}

func NewHandler(service *Service, uploader *utils.Uploader) *Handler {
	return &Handler{
		service:  service,
		uploader: uploader,
	}
}

type supervisorActionRequest struct {
	ActionNote string `json:"action_note"`
}

func (h *Handler) Index(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	phYear, _ := strconv.Atoi(c.DefaultQuery("ph_year", "0"))

	res, err := h.service.GetStaffLeaves(c.Request.Context(), userID, page, phYear)
	if err != nil {
		response.InternalError(c, "Gagal memuat data pengajuan cuti", nil)
		return
	}

	response.OK(c, "Data pengajuan cuti berhasil dimuat", res)
}

func (h *Handler) Store(c *gin.Context) {
	var input StoreLeaveInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Format data pengajuan cuti tidak valid.", err.Error())
		return
	}
	input.ClientIP = c.ClientIP()

	userID := c.GetUint(middleware.ContextUserID)
	msg, err := h.service.CreateLeaveRequest(c.Request.Context(), userID, input)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(c, valErr.Status, valErr.Message, nil)
			return
		}
		response.InternalError(c, "Gagal memproses pengajuan cuti", nil)
		return
	}

	response.Created(c, msg, nil)
}

func (h *Handler) StoreSick(c *gin.Context) {
	file, err := c.FormFile("medical_certificate")
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Wajib mengunggah foto / dokumen surat dokter.", nil)
		return
	}

	uploadRes, err := h.uploader.SaveFile(c, file, "medical_certificates")
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, err.Error(), nil)
		return
	}

	relPath := filepath.ToSlash(uploadRes.RelativePath)
	userID := c.GetUint(middleware.ContextUserID)

	msg, err := h.service.CreateSickLeave(c.Request.Context(), userID, StoreSickLeaveInput{
		StartDate:              c.PostForm("start_date"),
		EndDate:                c.PostForm("end_date"),
		Reason:                 c.PostForm("reason"),
		MedicalCertificatePath: relPath,
		ClientIP:               c.ClientIP(),
	})
	if err != nil {
		_ = h.uploader.DeleteFile(relPath)
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(c, valErr.Status, valErr.Message, nil)
			return
		}
		response.InternalError(c, "Gagal memproses pengajuan izin sakit", nil)
		return
	}

	response.Created(c, msg, nil)
}

func (h *Handler) Cancel(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || idVal == 0 {
		response.BadRequest(c, "ID pengajuan tidak valid", nil)
		return
	}

	userID := c.GetUint(middleware.ContextUserID)
	if err := h.service.CancelLeaveRequest(c.Request.Context(), userID, uint(idVal)); err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(c, valErr.Status, valErr.Message, nil)
			return
		}
		response.InternalError(c, "Gagal membatalkan pengajuan cuti", nil)
		return
	}

	response.OK(c, "Pengajuan cuti berhasil dibatalkan.", nil)
}

func (h *Handler) TeamRequests(c *gin.Context) {
	leaderID := c.GetUint(middleware.ContextUserID)
	statusFilter := c.DefaultQuery("status", StatusPending)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	phYear, _ := strconv.Atoi(c.DefaultQuery("ph_year", "0"))

	res, err := h.service.GetSupervisorLeaves(c.Request.Context(), leaderID, statusFilter, page, phYear)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(c, valErr.Status, valErr.Message, nil)
			return
		}
		response.InternalError(c, "Gagal memuat daftar pengajuan tim", nil)
		return
	}

	response.OK(c, "Daftar pengajuan tim berhasil dimuat", res)
}

func (h *Handler) VerifyStaffAttendance(c *gin.Context) {
	leaderID := c.GetUint(middleware.ContextUserID)
	targetUserID, err := strconv.ParseUint(c.Query("user_id"), 10, 64)
	if err != nil || targetUserID == 0 {
		response.BadRequest(c, "Parameter user_id wajib diisi.", nil)
		return
	}
	dateStr := c.Query("date")
	if dateStr == "" {
		response.BadRequest(c, "Parameter date wajib diisi.", nil)
		return
	}

	res, err := h.service.VerifyStaffAttendance(c.Request.Context(), leaderID, uint(targetUserID), dateStr)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(c, valErr.Status, valErr.Message, nil)
			return
		}
		response.InternalError(c, "Gagal memverifikasi presensi staf", nil)
		return
	}

	response.OK(c, "Verifikasi presensi staf berhasil dimuat", res)
}

func (h *Handler) Approve(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || idVal == 0 {
		response.BadRequest(c, "ID pengajuan tidak valid", nil)
		return
	}

	var req supervisorActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data persetujuan tidak valid.", err.Error())
		return
	}

	leaderID := c.GetUint(middleware.ContextUserID)
	msg, err := h.service.ApproveBySupervisor(c.Request.Context(), leaderID, uint(idVal), req.ActionNote, c.ClientIP())
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(c, valErr.Status, valErr.Message, nil)
			return
		}
		response.InternalError(c, "Gagal menyetujui pengajuan cuti", nil)
		return
	}

	response.OK(c, msg, nil)
}

func (h *Handler) Reject(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || idVal == 0 {
		response.BadRequest(c, "ID pengajuan tidak valid", nil)
		return
	}

	var req supervisorActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data penolakan tidak valid.", err.Error())
		return
	}

	leaderID := c.GetUint(middleware.ContextUserID)
	msg, err := h.service.RejectBySupervisor(c.Request.Context(), leaderID, uint(idVal), req.ActionNote)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(c, valErr.Status, valErr.Message, nil)
			return
		}
		response.InternalError(c, "Gagal menolak pengajuan cuti", nil)
		return
	}

	response.OK(c, msg, nil)
}
