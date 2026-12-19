package adminops

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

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

func handleErr(c *gin.Context, err error, fallback string) {
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		response.Error(c, valErr.Status, valErr.Message, nil)
		return
	}
	response.InternalError(c, fallback, nil)
}

func parseUintQuery(c *gin.Context, key string) uint {
	v, _ := strconv.ParseUint(c.Query(key), 10, 64)
	return uint(v)
}

func (h *Handler) Dashboard(c *gin.Context) {
	res, err := h.service.GetDashboard(
		c.Request.Context(),
		c.Query("start_date"),
		c.Query("end_date"),
		c.Query("top_start_date"),
		c.Query("top_end_date"),
	)
	if err != nil {
		response.InternalError(c, "Gagal memuat dashboard analitik admin", nil)
		return
	}
	response.OK(c, "Dashboard admin berhasil dimuat", res)
}

func (h *Handler) Attendances(c *gin.Context) {
	res, err := h.service.GetAdminAttendances(
		c.Request.Context(),
		c.Query("start_date"),
		c.Query("end_date"),
		parseUintQuery(c, "user_id"),
		parseUintQuery(c, "department_id"),
		parseUintQuery(c, "position_id"),
	)
	if err != nil {
		response.InternalError(c, "Gagal memuat rekap presensi", nil)
		return
	}
	response.OK(c, "Rekap presensi berhasil dimuat", res)
}

func (h *Handler) ExportAttendancesExcel(c *gin.Context) {
	data, filename, err := h.service.ExportAttendancesExcel(
		c.Request.Context(),
		c.Query("start_date"),
		c.Query("end_date"),
		parseUintQuery(c, "user_id"),
		parseUintQuery(c, "department_id"),
		parseUintQuery(c, "position_id"),
	)
	if err != nil {
		response.InternalError(c, "Gagal mengexport rekap presensi Excel", nil)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

func (h *Handler) StoreAbsenceNote(c *gin.Context) {
	var req struct {
		UserID         uint   `json:"user_id"`
		AttendanceDate string `json:"attendance_date"`
		AbsenceType    string `json:"absence_type"`
		DetailNote     string `json:"detail_note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data tidak valid", err.Error())
		return
	}
	adminID := c.GetUint(middleware.ContextUserID)
	if err := h.service.StoreAbsenceNote(c.Request.Context(), adminID, req.UserID, req.AttendanceDate, req.AbsenceType, req.DetailNote, c.ClientIP()); err != nil {
		handleErr(c, err, "Gagal menyimpan catatan ketidakhadiran")
		return
	}
	response.Created(c, "Catatan ketidakhadiran berhasil disimpan!", nil)
}

func (h *Handler) UpdateNote(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "ID presensi tidak valid", nil)
		return
	}
	var req struct {
		AbsenceType string `json:"absence_type"`
		DetailNote  string `json:"detail_note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data tidak valid", err.Error())
		return
	}
	adminID := c.GetUint(middleware.ContextUserID)
	if err := h.service.UpdateNote(c.Request.Context(), adminID, uint(id), req.AbsenceType, req.DetailNote); err != nil {
		handleErr(c, err, "Gagal memperbarui catatan absensi")
		return
	}
	response.OK(c, "Catatan absensi berhasil diperbarui!", nil)
}

func (h *Handler) DestroyNote(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "ID presensi tidak valid", nil)
		return
	}
	adminID := c.GetUint(middleware.ContextUserID)
	msg, err := h.service.DestroyNote(c.Request.Context(), adminID, uint(id))
	if err != nil {
		handleErr(c, err, "Gagal menghapus catatan absensi")
		return
	}
	response.OK(c, msg, nil)
}

func (h *Handler) AdjustCheckin(c *gin.Context) {
	var req struct {
		UserID         uint   `json:"user_id"`
		AttendanceDate string `json:"attendance_date"`
		CheckinTime    string `json:"checkin_time"`
		Note           string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data tidak valid", err.Error())
		return
	}
	adminID := c.GetUint(middleware.ContextUserID)
	if err := h.service.AdjustCheckin(c.Request.Context(), adminID, req.UserID, req.AttendanceDate, req.CheckinTime, req.Note, c.ClientIP()); err != nil {
		handleErr(c, err, "Gagal menyesuaikan jam masuk")
		return
	}
	response.OK(c, "Jam masuk berhasil disesuaikan!", nil)
}

func (h *Handler) AdjustCheckout(c *gin.Context) {
	var req struct {
		UserID         uint   `json:"user_id"`
		AttendanceDate string `json:"attendance_date"`
		CheckoutTime   string `json:"checkout_time"`
		Note           string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data tidak valid", err.Error())
		return
	}
	adminID := c.GetUint(middleware.ContextUserID)
	if err := h.service.AdjustCheckout(c.Request.Context(), adminID, req.UserID, req.AttendanceDate, req.CheckoutTime, req.Note, c.ClientIP()); err != nil {
		handleErr(c, err, "Gagal menyesuaikan jam pulang")
		return
	}
	response.OK(c, "Jam pulang berhasil disesuaikan!", nil)
}

func (h *Handler) ListLeaves(c *gin.Context) {
	year, _ := strconv.Atoi(c.Query("year"))
	month, _ := strconv.Atoi(c.Query("month"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	filterProrata := c.Query("filter_prorata") == "1"

	res, err := h.service.ListAdminLeaves(
		c.Request.Context(),
		parseUintQuery(c, "department_id"),
		c.Query("status"),
		year,
		month,
		c.Query("search"),
		filterProrata,
		page,
	)
	if err != nil {
		response.InternalError(c, "Gagal memuat data monitoring cuti", nil)
		return
	}
	response.OK(c, "Data monitoring cuti berhasil dimuat", res)
}

func (h *Handler) VerifyStaffAttendance(c *gin.Context) {
	userID := parseUintQuery(c, "user_id")
	dateStr := c.Query("date")
	res, err := h.service.VerifyStaffAttendance(c.Request.Context(), userID, dateStr)
	if err != nil {
		handleErr(c, err, "Gagal memverifikasi presensi staf")
		return
	}
	response.OK(c, "Hasil verifikasi presensi staf berhasil dimuat", res)
}
