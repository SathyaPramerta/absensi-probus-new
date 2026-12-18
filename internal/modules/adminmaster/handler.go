package adminmaster

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func handleServiceError(c *gin.Context, err error, fallback string) {
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		response.Error(c, valErr.Status, valErr.Message, nil)
		return
	}
	response.InternalError(c, fallback, nil)
}

func parseIDParam(c *gin.Context) (uint, bool) {
	v, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || v == 0 {
		response.BadRequest(c, "ID tidak valid", nil)
		return 0, false
	}
	return uint(v), true
}

// --- Departments ---

func (h *Handler) ListDepartments(c *gin.Context) {
	items, err := h.service.ListDepartments(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Gagal memuat data departemen", nil)
		return
	}
	response.OK(c, "Data departemen berhasil dimuat", items)
}

func (h *Handler) CreateDepartment(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data tidak valid", err.Error())
		return
	}
	item, err := h.service.CreateDepartment(c.Request.Context(), req.Name)
	if err != nil {
		handleServiceError(c, err, "Gagal menambahkan departemen")
		return
	}
	response.Created(c, "Departemen berhasil ditambahkan.", item)
}

func (h *Handler) UpdateDepartment(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data tidak valid", err.Error())
		return
	}
	item, err := h.service.UpdateDepartment(c.Request.Context(), id, req.Name)
	if err != nil {
		handleServiceError(c, err, "Gagal memperbarui departemen")
		return
	}
	response.OK(c, "Departemen berhasil diperbarui.", item)
}

func (h *Handler) DeleteDepartment(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.service.DeleteDepartment(c.Request.Context(), id); err != nil {
		handleServiceError(c, err, "Gagal menghapus departemen")
		return
	}
	response.OK(c, "Departemen berhasil dihapus.", nil)
}

// --- Positions ---

func (h *Handler) ListPositions(c *gin.Context) {
	items, err := h.service.ListPositions(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Gagal memuat data jabatan", nil)
		return
	}
	response.OK(c, "Data jabatan berhasil dimuat", items)
}

func (h *Handler) CreatePosition(c *gin.Context) {
	var req struct {
		Name     string `json:"name"`
		IsLeader bool   `json:"is_leader"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data tidak valid", err.Error())
		return
	}
	item, err := h.service.CreatePosition(c.Request.Context(), req.Name, req.IsLeader)
	if err != nil {
		handleServiceError(c, err, "Gagal menambahkan jabatan")
		return
	}
	response.Created(c, "Jabatan berhasil ditambahkan.", item)
}

func (h *Handler) UpdatePosition(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req struct {
		Name     string `json:"name"`
		IsLeader bool   `json:"is_leader"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data tidak valid", err.Error())
		return
	}
	item, err := h.service.UpdatePosition(c.Request.Context(), id, req.Name, req.IsLeader)
	if err != nil {
		handleServiceError(c, err, "Gagal memperbarui jabatan")
		return
	}
	response.OK(c, "Jabatan berhasil diperbarui.", item)
}

func (h *Handler) DeletePosition(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.service.DeletePosition(c.Request.Context(), id); err != nil {
		handleServiceError(c, err, "Gagal menghapus jabatan")
		return
	}
	response.OK(c, "Jabatan berhasil dihapus.", nil)
}

// --- Work Schedules ---

func (h *Handler) ListWorkSchedules(c *gin.Context) {
	items, err := h.service.ListWorkSchedules(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Gagal memuat jadwal kerja", nil)
		return
	}
	response.OK(c, "Jadwal kerja berhasil dimuat", items)
}

func (h *Handler) CreateWorkSchedule(c *gin.Context) {
	var req WorkScheduleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data jadwal kerja tidak valid", err.Error())
		return
	}
	item, err := h.service.CreateWorkSchedule(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "Gagal membuat jadwal kerja")
		return
	}
	response.Created(c, "Jadwal kerja berhasil dibuat.", item)
}

func (h *Handler) UpdateWorkSchedule(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req WorkScheduleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data jadwal kerja tidak valid", err.Error())
		return
	}
	item, err := h.service.UpdateWorkSchedule(c.Request.Context(), id, req)
	if err != nil {
		handleServiceError(c, err, "Gagal memperbarui jadwal kerja")
		return
	}
	response.OK(c, "Jadwal kerja berhasil diperbarui.", item)
}

func (h *Handler) DeleteWorkSchedule(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.service.DeleteWorkSchedule(c.Request.Context(), id); err != nil {
		handleServiceError(c, err, "Gagal menghapus jadwal kerja")
		return
	}
	response.OK(c, "Jadwal kerja berhasil dihapus.", nil)
}

// --- Users ---

func (h *Handler) ListUsers(c *gin.Context) {
	search := c.Query("search")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	res, err := h.service.ListUsers(c.Request.Context(), search, page)
	if err != nil {
		response.InternalError(c, "Gagal memuat data staff", nil)
		return
	}
	response.OK(c, "Data staff berhasil dimuat", res)
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req UserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data staff tidak valid", err.Error())
		return
	}
	item, err := h.service.CreateUser(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "Gagal menambahkan staff")
		return
	}
	response.Created(c, "Staff baru berhasil ditambahkan dengan PIN default: 123456.", item)
}

func (h *Handler) UpdateUser(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req UserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data staff tidak valid", err.Error())
		return
	}
	item, err := h.service.UpdateUser(c.Request.Context(), id, req)
	if err != nil {
		handleServiceError(c, err, "Gagal memperbarui profil staff")
		return
	}
	response.OK(c, "Data profil staff berhasil diperbarui.", item)
}

func (h *Handler) ResetUserPIN(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	msg, err := h.service.ResetUserPIN(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "Gagal mereset PIN staff")
		return
	}
	response.OK(c, msg, nil)
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.service.DeleteUser(c.Request.Context(), id); err != nil {
		handleServiceError(c, err, "Gagal menghapus akun staff")
		return
	}
	response.OK(c, "Akun staff berhasil dihapus.", nil)
}

// --- Reminders ---

func (h *Handler) ListReminders(c *gin.Context) {
	items, err := h.service.ListReminders(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Gagal memuat pengumuman", nil)
		return
	}
	response.OK(c, "Data pengumuman berhasil dimuat", items)
}

func (h *Handler) CreateReminder(c *gin.Context) {
	var req ReminderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data pengumuman tidak valid", err.Error())
		return
	}
	item, err := h.service.CreateReminder(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "Gagal menambahkan pengumuman")
		return
	}
	response.Created(c, "Pengumuman berhasil ditambahkan.", item)
}

func (h *Handler) UpdateReminder(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req ReminderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data pengumuman tidak valid", err.Error())
		return
	}
	item, err := h.service.UpdateReminder(c.Request.Context(), id, req)
	if err != nil {
		handleServiceError(c, err, "Gagal memperbarui pengumuman")
		return
	}
	response.OK(c, "Pengumuman berhasil diperbarui.", item)
}

func (h *Handler) DeleteReminder(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.service.DeleteReminder(c.Request.Context(), id); err != nil {
		handleServiceError(c, err, "Gagal menghapus pengumuman")
		return
	}
	response.OK(c, "Pengumuman berhasil dihapus.", nil)
}

// --- Office Locations & Mode Toggles ---

func (h *Handler) ListOfficeLocations(c *gin.Context) {
	res, err := h.service.ListOfficeLocations(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Gagal memuat lokasi kantor", nil)
		return
	}
	response.OK(c, "Data lokasi kantor berhasil dimuat", res)
}

func (h *Handler) CreateOfficeLocation(c *gin.Context) {
	var req OfficeLocationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data lokasi kantor tidak valid", err.Error())
		return
	}
	item, err := h.service.CreateOfficeLocation(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "Gagal menambahkan titik lokasi kantor")
		return
	}
	response.Created(c, "Titik lokasi kantor berhasil ditambahkan.", item)
}

func (h *Handler) UpdateOfficeLocation(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req OfficeLocationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data lokasi kantor tidak valid", err.Error())
		return
	}
	item, err := h.service.UpdateOfficeLocation(c.Request.Context(), id, req)
	if err != nil {
		handleServiceError(c, err, "Gagal memperbarui titik lokasi kantor")
		return
	}
	response.OK(c, "Titik lokasi kantor berhasil diperbarui.", item)
}

func (h *Handler) DeleteOfficeLocation(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.service.DeleteOfficeLocation(c.Request.Context(), id); err != nil {
		handleServiceError(c, err, "Gagal menghapus titik lokasi kantor")
		return
	}
	response.OK(c, "Titik lokasi kantor berhasil dihapus.", nil)
}

func (h *Handler) ToggleWFH(c *gin.Context) {
	msg, err := h.service.ToggleWFH(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Gagal mengubah Mode WFH", nil)
		return
	}
	response.OK(c, msg, nil)
}

func (h *Handler) ToggleLocal(c *gin.Context) {
	msg, err := h.service.ToggleLocal(c.Request.Context())
	if err != nil {
		response.InternalError(c, "Gagal mengubah Mode Local", nil)
		return
	}
	response.OK(c, msg, nil)
}

// --- Public Holidays ---

func (h *Handler) ListPublicHolidays(c *gin.Context) {
	year, _ := strconv.Atoi(c.Query("year"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	religion := c.Query("religion")
	search := c.Query("search")

	res, err := h.service.ListPublicHolidays(c.Request.Context(), year, religion, search, page)
	if err != nil {
		response.InternalError(c, "Gagal memuat hari libur", nil)
		return
	}
	response.OK(c, "Data hari libur berhasil dimuat", res)
}

func (h *Handler) CreatePublicHoliday(c *gin.Context) {
	var req PublicHolidayInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data hari libur tidak valid", err.Error())
		return
	}
	item, err := h.service.CreatePublicHoliday(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "Gagal menambahkan hari libur")
		return
	}
	response.Created(c, "Hari Libur Nasional / Cuti Bersama berhasil ditambahkan.", item)
}

func (h *Handler) UpdatePublicHoliday(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req PublicHolidayInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data hari libur tidak valid", err.Error())
		return
	}
	item, err := h.service.UpdatePublicHoliday(c.Request.Context(), id, req)
	if err != nil {
		handleServiceError(c, err, "Gagal memperbarui hari libur")
		return
	}
	response.OK(c, "Data Hari Libur berhasil diperbarui.", item)
}

func (h *Handler) DeletePublicHoliday(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.service.DeletePublicHoliday(c.Request.Context(), id); err != nil {
		handleServiceError(c, err, "Gagal menghapus hari libur")
		return
	}
	response.OK(c, "Hari Libur berhasil dihapus.", nil)
}

func (h *Handler) DownloadHolidayTemplate(c *gin.Context) {
	data, err := BuildPublicHolidayTemplateExcel()
	if err != nil {
		response.InternalError(c, "Gagal membuat template Excel", nil)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="template-hari-libur.xlsx"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

func (h *Handler) BulkStoreHolidays(c *gin.Context) {
	var req BulkHolidayInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Format data bulk tidak valid", err.Error())
		return
	}
	msg, err := h.service.BulkInsertHolidays(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "Gagal menyimpan bulk hari libur")
		return
	}
	response.Created(c, msg, nil)
}

func (h *Handler) BulkImportHolidays(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Pilih file Excel (.xlsx) atau CSV terlebih dahulu.", nil)
		return
	}
	if fileHeader.Size > 5*1024*1024 {
		response.Error(c, http.StatusUnprocessableEntity, "Ukuran file maksimal 5 MB.", nil)
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		response.InternalError(c, "Gagal membuka file upload", nil)
		return
	}
	defer func() { _ = f.Close() }()

	content, err := io.ReadAll(io.LimitReader(f, 5*1024*1024+1))
	if err != nil {
		response.InternalError(c, "Gagal membaca isi file upload", nil)
		return
	}
	if len(content) > 5*1024*1024 {
		response.Error(c, http.StatusUnprocessableEntity, "Ukuran file maksimal 5 MB.", nil)
		return
	}

	skipDup := c.PostForm("skip_duplicates") == "1" || c.PostForm("skip_duplicates") == "true"
	msg, err := h.service.BulkImportHolidayFile(c.Request.Context(), fileHeader.Filename, content, skipDup)
	if err != nil {
		handleServiceError(c, err, "Gagal mengimport data hari libur")
		return
	}
	response.Created(c, msg, nil)
}
