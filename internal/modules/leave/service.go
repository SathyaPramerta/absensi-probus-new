package leave

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/probus/absensi-probus-v2/pkg/utils"
	"gorm.io/gorm"
)

type ValidationError struct {
	Status  int
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type QuotaSummaryDTO struct {
	IsEligible         bool    `json:"is_eligible"`
	QuotaTotal         int     `json:"quota_total"`
	UsedDays           int     `json:"used_days"`
	RemainingDays      int     `json:"remaining_days"`
	CanTakeAnnualLeave bool    `json:"can_take_annual_leave"`
	OfficialDate       *string `json:"official_date"`
	JoinDate           *string `json:"join_date"`
	Religion           *string `json:"religion"`
}

type PdfPayloadItemDTO struct {
	Category string `json:"category"`
	Period   string `json:"period"`
	Days     int    `json:"days"`
	Note     string `json:"note"`
}

type PdfPayloadDTO struct {
	ID                    uint                `json:"id"`
	DocNumber             string              `json:"doc_number"`
	StaffName             string              `json:"staff_name"`
	StaffEmail            string              `json:"staff_email"`
	Department            string              `json:"department"`
	Position              string              `json:"position"`
	DateRange             string              `json:"date_range"`
	StartDateISO          string              `json:"start_date_iso"`
	TotalDays             int                 `json:"total_days"`
	Reason                string              `json:"reason"`
	StatusLabel           string              `json:"status_label"`
	ApproverName          string              `json:"approver_name"`
	ActionAt              string              `json:"action_at"`
	ActionNote            string              `json:"action_note"`
	CreatedAt             string              `json:"created_at"`
	HasMedicalCertificate bool                `json:"has_medical_certificate"`
	Items                 []PdfPayloadItemDTO `json:"items"`
}

type LeaveRequestItemDTO struct {
	ID        uint    `json:"id"`
	StartDate string  `json:"start_date"`
	EndDate   string  `json:"end_date"`
	Category  string  `json:"category"`
	DaysCount int     `json:"days_count"`
	Note      *string `json:"note"`
}

type LeaveRequestDTO struct {
	ID                    uint                  `json:"id"`
	UserID                uint                  `json:"user_id"`
	UserName              string                `json:"user_name,omitempty"`
	UserDepartment        string                `json:"user_department,omitempty"`
	UserPosition          string                `json:"user_position,omitempty"`
	DepartmentID          uint                  `json:"department_id"`
	StartDate             string                `json:"start_date"`
	EndDate               string                `json:"end_date"`
	TotalDays             int                   `json:"total_days"`
	LeaveDays             int                   `json:"leave_days"`
	TukarOffDays          int                   `json:"tukar_off_days"`
	PublicHolidayDays     int                   `json:"public_holiday_days"`
	LeaveDutyDays         int                   `json:"leave_duty_days"`
	SpecialLeaveDays      int                   `json:"special_leave_days"`
	EarlyLeaveDays        int                   `json:"early_leave_days"`
	LateArrivalDays       int                   `json:"late_arrival_days"`
	SickDays              int                   `json:"sick_days"`
	PaidDays              int                   `json:"paid_days"`
	UnpaidDays            int                   `json:"unpaid_days"`
	Reason                string                `json:"reason"`
	MedicalCertificateURL *string               `json:"medical_certificate_url"`
	Status                string                `json:"status"`
	StatusLabel           string                `json:"status_label"`
	ApproverName          *string               `json:"approver_name"`
	ActionAt              *string               `json:"action_at"`
	ActionNote            *string               `json:"action_note"`
	CreatedAt             string                `json:"created_at"`
	Items                 []LeaveRequestItemDTO `json:"items"`
	PdfPayload            *PdfPayloadDTO        `json:"pdf_payload,omitempty"`
}

type PublicHolidayDTO struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	HolidayDate string  `json:"holiday_date"`
	Description *string `json:"description"`
	Religion    *string `json:"religion"`
}

type StaffLeavesResponse struct {
	Quota                 QuotaSummaryDTO    `json:"quota"`
	LeaveRequests         []LeaveRequestDTO  `json:"leave_requests"`
	PublicHolidays        []PublicHolidayDTO `json:"public_holidays"`
	PHYear                int                `json:"ph_year"`
	AvailableHolidayYears []int              `json:"available_holiday_years"`
	Page                  int                `json:"page"`
	Limit                 int                `json:"limit"`
	TotalRows             int64              `json:"total_rows"`
	TotalPages            int                `json:"total_pages"`
}

type DepartmentUserDTO struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type SupervisorLeavesResponse struct {
	Requests              []LeaveRequestDTO   `json:"requests"`
	StatusFilter          string              `json:"status_filter"`
	PendingCount          int64               `json:"pending_count"`
	DepartmentUsers       []DepartmentUserDTO `json:"department_users"`
	PublicHolidays        []PublicHolidayDTO  `json:"public_holidays"`
	PHYear                int                 `json:"ph_year"`
	AvailableHolidayYears []int               `json:"available_holiday_years"`
	Page                  int                 `json:"page"`
	Limit                 int                 `json:"limit"`
	TotalRows             int64               `json:"total_rows"`
	TotalPages            int                 `json:"total_pages"`
}

type LeaveItemInput struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Category  string `json:"category"`
	Note      string `json:"note"`
}

type StoreLeaveInput struct {
	StartDate string           `json:"start_date"`
	EndDate   string           `json:"end_date"`
	Reason    string           `json:"reason"`
	Items     []LeaveItemInput `json:"items"`
	ClientIP  string           `json:"-"`
}

type StoreSickLeaveInput struct {
	StartDate              string `json:"-"`
	EndDate                string `json:"-"`
	Reason                 string `json:"-"`
	MedicalCertificatePath string `json:"-"`
	ClientIP               string `json:"-"`
}

type VerifyAttendanceResponse struct {
	Staff struct {
		ID         uint   `json:"id"`
		Name       string `json:"name"`
		Position   string `json:"position"`
		Department string `json:"department"`
	} `json:"staff"`
	Date              string   `json:"date"`
	DayName           string   `json:"day_name"`
	FormattedDate     string   `json:"formatted_date"`
	IsPhysicalPresent bool     `json:"is_physical_present"`
	IsHoliday         bool     `json:"is_holiday"`
	HolidayName       *string  `json:"holiday_name"`
	IsWeekend         bool     `json:"is_weekend"`
	FirstIn           *string  `json:"first_in"`
	LastOut           *string  `json:"last_out"`
	TotalTaps         int      `json:"total_taps"`
	Device            *string  `json:"device"`
	IPAddress         *string  `json:"ip_address"`
	Location          *string  `json:"location"`
	LocationCoords    *string  `json:"location_coords"`
	Notes             []string `json:"notes"`
	RawRecordsCount   int      `json:"raw_records_count"`
}

type parsedItem struct {
	StartDate time.Time
	EndDate   time.Time
	Category  string
	DaysCount int
	Note      *string
}

type Service struct {
	repo                *Repository
	attendanceSecretKey string
}

func NewService(repo *Repository, attendanceSecretKey string) *Service {
	return &Service{
		repo:                repo,
		attendanceSecretKey: attendanceSecretKey,
	}
}

func IsEligibleForAnnualLeave(officialDate *time.Time, targetDate time.Time) bool {
	if officialDate == nil {
		return false
	}
	eligibleDate := dateOnly(*officialDate).AddDate(1, 0, 0)
	return !dateOnly(targetDate).Before(eligibleDate)
}

func CalculateEligibleLeaveQuota(user *StaffUser, targetYear int) int {
	if user.LeaveQuotaOverride != nil && user.LeaveQuotaOverrideYear != nil && int(*user.LeaveQuotaOverrideYear) == targetYear {
		return int(*user.LeaveQuotaOverride)
	}
	if user.OfficialDate == nil {
		return 0
	}
	eligibleDate := dateOnly(*user.OfficialDate).AddDate(1, 0, 0)
	if eligibleDate.Year() > targetYear {
		return 0
	}
	if eligibleDate.Year() == targetYear {
		rem := 12 - int(eligibleDate.Month()) + 1
		if rem < 0 {
			return 0
		}
		return rem
	}
	return 12
}

func CountWorkingDays(start, end time.Time) int {
	s := dateOnly(start)
	e := dateOnly(end)
	days := 0
	for cur := s; !cur.After(e); cur = cur.AddDate(0, 0, 1) {
		if cur.Weekday() != time.Sunday {
			days++
		}
	}
	return days
}

func ValidateAndNormalizeItems(mainStart, mainEnd time.Time, rawItems []LeaveItemInput) ([]parsedItem, int, error) {
	mainTotalDays := CountWorkingDays(mainStart, mainEnd)
	if mainTotalDays <= 0 {
		return nil, 0, &ValidationError{
			Status:  http.StatusUnprocessableEntity,
			Message: "Rentang tanggal yang dipilih hanya terdiri dari hari Minggu (hari libur rutin). Tidak ada hari kerja yang dapat diajukan.",
		}
	}

	if len(rawItems) == 0 {
		return nil, 0, &ValidationError{
			Status:  http.StatusUnprocessableEntity,
			Message: "Detail rincian rentang cuti harus diisi.",
		}
	}

	items := make([]parsedItem, 0, len(rawItems))
	for _, ri := range rawItems {
		if !isValidCategory(ri.Category) {
			return nil, 0, &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: "Kategori rincian cuti tidak valid: " + ri.Category,
			}
		}
		s, errS := parseDateOnly(ri.StartDate)
		e, errE := parseDateOnly(ri.EndDate)
		if errS != nil || errE != nil {
			return nil, 0, &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: "Format tanggal pada rincian cuti tidak valid.",
			}
		}
		if e.Before(s) {
			return nil, 0, &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: "Tanggal selesai pada rincian harus sama atau setelah tanggal mulai.",
			}
		}
		var notePtr *string
		if trimmed := strings.TrimSpace(ri.Note); trimmed != "" {
			notePtr = &trimmed
		}
		items = append(items, parsedItem{
			StartDate: s,
			EndDate:   e,
			Category:  ri.Category,
			DaysCount: CountWorkingDays(s, e),
			Note:      notePtr,
		})
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].StartDate.Before(items[j].StartDate)
	})

	for idx, it := range items {
		if it.DaysCount == 0 {
			return nil, 0, &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: fmt.Sprintf("Rincian kategori ke-%d (%s - %s) memiliki durasi 0 hari kerja karena tepat jatuh pada hari Minggu (hari libur rutin).", idx+1, it.StartDate.Format("02/01/2006"), it.EndDate.Format("02/01/2006")),
			}
		}
	}

	firstItem := items[0]
	lastItem := items[len(items)-1]

	if !firstItem.StartDate.Equal(mainStart) {
		if firstItem.StartDate.Before(mainStart) || !gapIsOnlySundays(mainStart, firstItem.StartDate) {
			return nil, 0, &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: fmt.Sprintf("Tanggal mulai pada rincian pertama (%s) harus sama dengan tanggal awal pengajuan utama (%s).", firstItem.StartDate.Format("02/01/2006"), mainStart.Format("02/01/2006")),
			}
		}
	}

	if !lastItem.EndDate.Equal(mainEnd) {
		if mainEnd.Before(lastItem.EndDate) || !gapIsOnlySundays(lastItem.EndDate.AddDate(0, 0, 1), mainEnd.AddDate(0, 0, 1)) {
			return nil, 0, &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: fmt.Sprintf("Tanggal selesai pada rincian terakhir (%s) harus sama dengan tanggal akhir pengajuan utama (%s).", lastItem.EndDate.Format("02/01/2006"), mainEnd.Format("02/01/2006")),
			}
		}
	}

	for i := 1; i < len(items); i++ {
		prevEnd := items[i-1].EndDate
		currStart := items[i].StartDate
		expectedStart := prevEnd.AddDate(0, 0, 1)
		if !currStart.Equal(expectedStart) {
			if !currStart.After(prevEnd) || !gapIsOnlySundays(expectedStart, currStart) {
				return nil, 0, &ValidationError{
					Status:  http.StatusUnprocessableEntity,
					Message: fmt.Sprintf("Terdapat rentang yang bolong atau bertumpuk antara item ke-%d dan ke-%d. Pastikan seluruh hari kerja dari awal sampai akhir terisi berurutan tanpa celah.", i, i+1),
				}
			}
		}
	}

	sumItemsDays := 0
	for _, it := range items {
		sumItemsDays += it.DaysCount
	}
	if sumItemsDays != mainTotalDays {
		return nil, 0, &ValidationError{
			Status:  http.StatusUnprocessableEntity,
			Message: fmt.Sprintf("Total akumulasi hari kerja pada detail (%d hari) tidak sama dengan rentang pengajuan utama (%d hari, hari Minggu tidak dihitung). Pastikan seluruh hari kerja terisi!", sumItemsDays, mainTotalDays),
		}
	}

	return items, mainTotalDays, nil
}

func (s *Service) GetStaffLeaves(ctx context.Context, userID uint, page, phYearParam int) (*StaffLeavesResponse, error) {
	if page < 1 {
		page = 1
	}
	const limit = 10

	user, err := s.repo.FindStaffByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := utils.Now()
	currentYear := now.Year()

	isEligible := IsEligibleForAnnualLeave(user.OfficialDate, now)
	quotaTotal := CalculateEligibleLeaveQuota(user, currentYear)
	usedDays, err := s.repo.GetUsedLeaveDays(ctx, userID, currentYear)
	if err != nil {
		return nil, err
	}
	remainingDays := quotaTotal - usedDays
	if remainingDays < 0 {
		remainingDays = 0
	}

	rows, total, err := s.repo.ListUserLeaveRequests(ctx, userID, page, limit)
	if err != nil {
		return nil, err
	}

	holidays, resolvedYear, availYears, err := s.resolveHolidayReference(ctx, user.Religion, phYearParam, currentYear)
	if err != nil {
		return nil, err
	}

	dtos := make([]LeaveRequestDTO, 0, len(rows))
	for i := range rows {
		dtos = append(dtos, toLeaveRequestDTO(&rows[i], user))
	}

	totalPages := int((total + limit - 1) / limit)

	var officialStr, joinStr *string
	if user.OfficialDate != nil {
		v := user.OfficialDate.Format("2006-01-02")
		officialStr = &v
	}
	if user.JoinDate != nil {
		v := user.JoinDate.Format("2006-01-02")
		joinStr = &v
	}

	return &StaffLeavesResponse{
		Quota: QuotaSummaryDTO{
			IsEligible:         isEligible,
			QuotaTotal:         quotaTotal,
			UsedDays:           usedDays,
			RemainingDays:      remainingDays,
			CanTakeAnnualLeave: isEligible && remainingDays > 0,
			OfficialDate:       officialStr,
			JoinDate:           joinStr,
			Religion:           user.Religion,
		},
		LeaveRequests:         dtos,
		PublicHolidays:        holidays,
		PHYear:                resolvedYear,
		AvailableHolidayYears: availYears,
		Page:                  page,
		Limit:                 limit,
		TotalRows:             total,
		TotalPages:            totalPages,
	}, nil
}

func (s *Service) CreateLeaveRequest(ctx context.Context, userID uint, input StoreLeaveInput) (string, error) {
	user, err := s.repo.FindStaffByID(ctx, userID)
	if err != nil {
		return "", err
	}

	reason := strings.TrimSpace(input.Reason)
	if reason == "" || len([]rune(reason)) > 1000 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Alasan pengajuan wajib diisi (maksimal 1000 karakter)."}
	}

	mainStart, errS := parseDateOnly(input.StartDate)
	mainEnd, errE := parseDateOnly(input.EndDate)
	if errS != nil || errE != nil {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format tanggal mulai atau akhir tidak valid."}
	}
	if mainEnd.Before(mainStart) {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tanggal akhir harus sama atau setelah tanggal mulai."}
	}

	hasOverlap, err := s.repo.HasOverlappingActiveLeave(ctx, userID, mainStart.Format("2006-01-02"), mainEnd.Format("2006-01-02"))
	if err != nil {
		return "", err
	}
	if hasOverlap {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Anda sudah memiliki permohonan cuti aktif (Menunggu/Disetujui) pada rentang tanggal tersebut."}
	}

	items, mainTotalDays, err := ValidateAndNormalizeItems(mainStart, mainEnd, input.Items)
	if err != nil {
		return "", err
	}

	var leaveDays, tukarOffDays, publicHolidayDays, leaveDutyDays, specialLeaveDays, earlyLeaveDays, lateArrivalDays int
	for _, it := range items {
		switch it.Category {
		case CategoryCuti:
			leaveDays += it.DaysCount
		case CategoryTukarPH:
			tukarOffDays += it.DaysCount
		case CategoryPublicHoliday:
			publicHolidayDays += it.DaysCount
		case CategoryIzinTinggalTugas:
			leaveDutyDays += it.DaysCount
		case CategoryCutiKhusus:
			specialLeaveDays += it.DaysCount
		case CategoryIzinPulangCepat:
			earlyLeaveDays += it.DaysCount
		case CategoryIzinDatangTelat:
			lateArrivalDays += it.DaysCount
		}
	}

	now := utils.Now()
	isEligible := IsEligibleForAnnualLeave(user.OfficialDate, now)
	quotaTotal := CalculateEligibleLeaveQuota(user, now.Year())
	usedDays, err := s.repo.GetUsedLeaveDays(ctx, userID, now.Year())
	if err != nil {
		return "", err
	}
	remaining := quotaTotal - usedDays
	if remaining < 0 {
		remaining = 0
	}
	canTakeAnnualLeave := isEligible && remaining > 0

	if leaveDays > 0 {
		if !isEligible {
			return "", &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: "Anda belum eligible untuk mengambil Cuti Tahunan (belum genap 1 tahun masa kerja resmi). Silakan gunakan kategori \"Izin Meninggalkan Tugas\".",
			}
		}
		if remaining <= 0 {
			return "", &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: "Sisa kuota cuti tahunan Anda saat ini sudah habis (0 hari). Silakan gunakan kategori \"Izin Meninggalkan Tugas\".",
			}
		}
		if leaveDays > remaining {
			return "", &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: fmt.Sprintf("Pengajuan Cuti (%d hari) melebihi sisa kuota cuti tahunan Anda (%d hari).", leaveDays, remaining),
			}
		}
	}

	if leaveDutyDays > 0 && canTakeAnnualLeave {
		return "", &ValidationError{
			Status:  http.StatusUnprocessableEntity,
			Message: "Kategori \"Izin Meninggalkan Tugas\" hanya diperuntukkan bagi staf yang belum genap 1 tahun masa kerja resmi atau jatah cuti tahunannya sudah habis (0 hari).",
		}
	}

	isLeader := user.Position != nil && user.Position.IsLeader.Bool()
	status := StatusPending
	var approvedBy *uint
	var actionAt *time.Time
	var actionNote *string
	if isLeader {
		status = StatusApproved
		approvedBy = &user.ID
		actionAt = &now
		note := "Otomatis disetujui (Pengajuan oleh Leader/Atasan)"
		actionNote = &note
	}

	lr := &LeaveRequest{
		UserID:            user.ID,
		DepartmentID:      user.DepartmentID,
		StartDate:         mainStart,
		EndDate:           mainEnd,
		TotalDays:         int16(mainTotalDays),
		LeaveDays:         int16(leaveDays),
		TukarOffDays:      int16(tukarOffDays),
		PublicHolidayDays: int16(publicHolidayDays),
		LeaveDutyDays:     int16(leaveDutyDays),
		SpecialLeaveDays:  int16(specialLeaveDays),
		EarlyLeaveDays:    int16(earlyLeaveDays),
		LateArrivalDays:   int16(lateArrivalDays),
		PaidDays:          int16(leaveDays + tukarOffDays + publicHolidayDays + specialLeaveDays + earlyLeaveDays + lateArrivalDays),
		UnpaidDays:        int16(leaveDutyDays),
		Reason:            reason,
		Status:            status,
		ApprovedBy:        approvedBy,
		ActionAt:          actionAt,
		ActionNote:        actionNote,
	}

	err = s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(lr).Error; err != nil {
			return err
		}

		dbItems := make([]LeaveRequestItem, 0, len(items))
		for _, it := range items {
			row := LeaveRequestItem{
				LeaveRequestID: lr.ID,
				StartDate:      it.StartDate,
				EndDate:        it.EndDate,
				Category:       it.Category,
				DaysCount:      int16(it.DaysCount),
				Note:           it.Note,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			dbItems = append(dbItems, row)
		}
		lr.Items = dbItems

		if isLeader {
			actor := fmt.Sprintf("Leader #%d (%s)", user.ID, user.Name)
			if err := s.generateAttendanceRecordsForLeaveTx(tx, lr, actor, input.ClientIP); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	if isLeader {
		return "Pengajuan cuti/off Anda berhasil dibuat dan langsung disetujui otomatis sebagai Leader.", nil
	}
	return "Pengajuan cuti/off berhasil diajukan dan sedang menunggu persetujuan Leader.", nil
}

func (s *Service) CreateSickLeave(ctx context.Context, userID uint, input StoreSickLeaveInput) (string, error) {
	user, err := s.repo.FindStaffByID(ctx, userID)
	if err != nil {
		return "", err
	}

	now := utils.Now()
	today := dateOnly(now)

	mainStart, errS := parseDateOnly(input.StartDate)
	mainEnd, errE := parseDateOnly(input.EndDate)
	if errS != nil || errE != nil {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format tanggal sakit tidak valid."}
	}
	if mainStart.Before(today) {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tanggal mulai sakit tidak boleh sebelum hari ini."}
	}
	if mainEnd.Before(mainStart) {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tanggal akhir sakit harus sama atau setelah tanggal mulai."}
	}

	reason := strings.TrimSpace(input.Reason)
	if reason == "" || len([]rune(reason)) > 1000 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Wajib mengisi diagnosa atau alasan sakit (maksimal 1000 karakter)."}
	}

	totalDays := CountWorkingDays(mainStart, mainEnd)
	if totalDays <= 0 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Rentang tanggal sakit yang dipilih hanya terdiri dari hari Minggu (hari libur rutin)."}
	}

	startStr := mainStart.Format("2006-01-02")
	endStr := mainEnd.Format("2006-01-02")

	hasOverlap, err := s.repo.HasOverlappingActiveLeave(ctx, userID, startStr, endStr)
	if err != nil {
		return "", err
	}
	if hasOverlap {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Anda sudah memiliki permohonan cuti / izin aktif pada rentang tanggal tersebut."}
	}

	existingPhysical, err := s.repo.FindPhysicalAttendanceInRange(ctx, userID, startStr, endStr)
	if err != nil {
		return "", err
	}
	if existingPhysical != nil {
		return "", &ValidationError{
			Status:  http.StatusUnprocessableEntity,
			Message: fmt.Sprintf("Anda sudah tercatat melakukan presensi hadir pada tanggal %s. Pengajuan sakit tidak dapat diproses untuk tanggal yang sudah ada presensi masuk.", existingPhysical.AttendanceDate.Format("02/01/2006")),
		}
	}

	actionNote := "Otomatis disetujui sistem (Izin Sakit dengan Surat Keterangan Dokter)"
	lr := &LeaveRequest{
		UserID:                 user.ID,
		DepartmentID:           user.DepartmentID,
		StartDate:              mainStart,
		EndDate:                mainEnd,
		TotalDays:              int16(totalDays),
		SickDays:               int16(totalDays),
		PaidDays:               int16(totalDays),
		Reason:                 reason,
		MedicalCertificatePath: &input.MedicalCertificatePath,
		Status:                 StatusApproved,
		ActionAt:               &now,
		ActionNote:             &actionNote,
	}

	err = s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(lr).Error; err != nil {
			return err
		}
		itemNote := "Surat Dokter Terlampir"
		item := LeaveRequestItem{
			LeaveRequestID: lr.ID,
			StartDate:      mainStart,
			EndDate:        mainEnd,
			Category:       CategorySakit,
			DaysCount:      int16(totalDays),
			Note:           &itemNote,
		}
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
		lr.Items = []LeaveRequestItem{item}
		return s.generateAttendanceRecordsForLeaveTx(tx, lr, "Sistem (Izin Sakit Mandiri)", input.ClientIP)
	})
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Pengajuan izin sakit (%d hari) berhasil dikirim dan otomatis disetujui. Record absensi telah dibuat dan kuota cuti tahunan Anda tetap utuh.", totalDays), nil
}

func (s *Service) CancelLeaveRequest(ctx context.Context, userID, leaveRequestID uint) error {
	lr, err := s.repo.FindLeaveRequestByID(ctx, leaveRequestID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Pengajuan cuti tidak ditemukan."}
		}
		return err
	}

	if lr.UserID != userID {
		return &ValidationError{Status: http.StatusForbidden, Message: "Anda tidak berhak membatalkan pengajuan ini."}
	}
	if lr.Status != StatusPending {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Hanya pengajuan dengan status Menunggu yang dapat dibatalkan."}
	}

	now := utils.Now()
	note := "Dibatalkan oleh staf pemohon"
	return s.repo.DB().WithContext(ctx).
		Model(&LeaveRequest{}).
		Where("id = ?", lr.ID).
		Updates(map[string]any{
			"status":      StatusCancelled,
			"action_at":   now,
			"action_note": note,
		}).Error
}

func (s *Service) GetSupervisorLeaves(ctx context.Context, leaderID uint, statusFilter string, page, phYearParam int) (*SupervisorLeavesResponse, error) {
	if page < 1 {
		page = 1
	}
	const limit = 10
	if statusFilter == "" {
		statusFilter = StatusPending
	}

	leader, err := s.repo.FindStaffByID(ctx, leaderID)
	if err != nil {
		return nil, err
	}
	if leader.Position == nil || !leader.Position.IsLeader.Bool() {
		return nil, &ValidationError{Status: http.StatusForbidden, Message: "Akses khusus Leader / Atasan Departemen."}
	}

	rows, total, pendingCount, err := s.repo.ListTeamLeaveRequests(ctx, leader.DepartmentID, leader.ID, statusFilter, page, limit)
	if err != nil {
		return nil, err
	}

	deptUsers, err := s.repo.ListDepartmentUsers(ctx, leader.DepartmentID, leader.ID)
	if err != nil {
		return nil, err
	}

	now := utils.Now()
	holidays, resolvedYear, availYears, err := s.resolveHolidayReference(ctx, leader.Religion, phYearParam, now.Year())
	if err != nil {
		return nil, err
	}

	reqs := make([]LeaveRequestDTO, 0, len(rows))
	for i := range rows {
		reqs = append(reqs, toLeaveRequestDTO(&rows[i], rows[i].User))
	}

	duDTOs := make([]DepartmentUserDTO, 0, len(deptUsers))
	for _, u := range deptUsers {
		duDTOs = append(duDTOs, DepartmentUserDTO{ID: u.ID, Name: u.Name})
	}

	totalPages := int((total + limit - 1) / limit)
	return &SupervisorLeavesResponse{
		Requests:              reqs,
		StatusFilter:          statusFilter,
		PendingCount:          pendingCount,
		DepartmentUsers:       duDTOs,
		PublicHolidays:        holidays,
		PHYear:                resolvedYear,
		AvailableHolidayYears: availYears,
		Page:                  page,
		Limit:                 limit,
		TotalRows:             total,
		TotalPages:            totalPages,
	}, nil
}

func (s *Service) ApproveBySupervisor(ctx context.Context, leaderID, leaveRequestID uint, actionNote, clientIP string) (string, error) {
	leader, err := s.repo.FindStaffByID(ctx, leaderID)
	if err != nil {
		return "", err
	}
	lr, err := s.repo.FindLeaveRequestByID(ctx, leaveRequestID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", &ValidationError{Status: http.StatusNotFound, Message: "Pengajuan cuti tidak ditemukan."}
		}
		return "", err
	}

	if leader.Position == nil || !leader.Position.IsLeader.Bool() || lr.DepartmentID != leader.DepartmentID {
		return "", &ValidationError{Status: http.StatusForbidden, Message: "Anda tidak memiliki wewenang untuk menyetujui permohonan ini."}
	}
	if lr.Status != StatusPending {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Permohonan ini sudah diproses sebelumnya."}
	}

	note := strings.TrimSpace(actionNote)
	if len([]rune(note)) < 3 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Catatan persetujuan minimal 3 karakter."}
	}
	if len([]rune(note)) > 500 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Catatan persetujuan maksimal 500 karakter."}
	}

	now := utils.Now()
	err = s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&LeaveRequest{}).
			Where("id = ?", lr.ID).
			Updates(map[string]any{
				"status":      StatusApproved,
				"approved_by": leader.ID,
				"action_at":   now,
				"action_note": note,
			}).Error; err != nil {
			return err
		}

		actor := fmt.Sprintf("Leader #%d (%s)", leader.ID, leader.Name)
		return s.generateAttendanceRecordsForLeaveTx(tx, lr, actor, clientIP)
	})
	if err != nil {
		return "", err
	}

	staffName := "staf"
	if lr.User != nil {
		staffName = lr.User.Name
	}
	return fmt.Sprintf("Permohonan cuti staf %s berhasil disetujui.", staffName), nil
}

func (s *Service) RejectBySupervisor(ctx context.Context, leaderID, leaveRequestID uint, actionNote string) (string, error) {
	leader, err := s.repo.FindStaffByID(ctx, leaderID)
	if err != nil {
		return "", err
	}
	lr, err := s.repo.FindLeaveRequestByID(ctx, leaveRequestID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", &ValidationError{Status: http.StatusNotFound, Message: "Pengajuan cuti tidak ditemukan."}
		}
		return "", err
	}

	if leader.Position == nil || !leader.Position.IsLeader.Bool() || lr.DepartmentID != leader.DepartmentID {
		return "", &ValidationError{Status: http.StatusForbidden, Message: "Anda tidak memiliki wewenang untuk menolak permohonan ini."}
	}
	if lr.Status != StatusPending {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Permohonan ini sudah diproses sebelumnya."}
	}

	note := strings.TrimSpace(actionNote)
	if note == "" {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Wajib mengisi alasan penolakan cuti."}
	}
	if len([]rune(note)) > 500 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Alasan penolakan maksimal 500 karakter."}
	}

	now := utils.Now()
	if err := s.repo.DB().WithContext(ctx).
		Model(&LeaveRequest{}).
		Where("id = ?", lr.ID).
		Updates(map[string]any{
			"status":      StatusRejected,
			"approved_by": leader.ID,
			"action_at":   now,
			"action_note": note,
		}).Error; err != nil {
		return "", err
	}

	staffName := "staf"
	if lr.User != nil {
		staffName = lr.User.Name
	}
	return fmt.Sprintf("Permohonan cuti staf %s telah ditolak.", staffName), nil
}

func (s *Service) VerifyStaffAttendance(ctx context.Context, leaderID, targetUserID uint, dateStr string) (*VerifyAttendanceResponse, error) {
	leader, err := s.repo.FindStaffByID(ctx, leaderID)
	if err != nil {
		return nil, err
	}
	if leader.Position == nil || !leader.Position.IsLeader.Bool() {
		return nil, &ValidationError{Status: http.StatusForbidden, Message: "Hanya Leader Departemen yang berhak memverifikasi presensi staf."}
	}

	target, err := s.repo.FindStaffByID(ctx, targetUserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Staf tidak ditemukan."}
		}
		return nil, err
	}
	if target.DepartmentID != leader.DepartmentID {
		return nil, &ValidationError{Status: http.StatusForbidden, Message: "Staf yang dipilih tidak berada di departemen Anda."}
	}

	d, err := parseDateOnly(dateStr)
	if err != nil {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format tanggal tidak valid."}
	}
	dateISO := d.Format("2006-01-02")

	records, err := s.repo.ListAttendanceOnDate(ctx, target.ID, dateISO)
	if err != nil {
		return nil, err
	}

	physical := make([]AttendanceRecord, 0)
	notesSet := make(map[string]bool)
	notes := make([]string, 0)

	for _, rec := range records {
		if rec.AttendanceTime != nil {
			physical = append(physical, rec)
		}
		if rec.Note != nil && strings.TrimSpace(*rec.Note) != "" {
			if !notesSet[*rec.Note] {
				notesSet[*rec.Note] = true
				notes = append(notes, *rec.Note)
			}
		}
	}

	ph, err := s.repo.FindPublicHolidayForUserOnDate(ctx, target.Religion, dateISO)
	if err != nil {
		return nil, err
	}

	var resp VerifyAttendanceResponse
	resp.Staff.ID = target.ID
	resp.Staff.Name = target.Name
	resp.Staff.Position = "-"
	if target.Position != nil {
		resp.Staff.Position = target.Position.Name
	}
	resp.Staff.Department = "-"
	if target.Department != nil {
		resp.Staff.Department = target.Department.Name
	}

	dayNamesID := map[time.Weekday]string{
		time.Sunday:    "Minggu",
		time.Monday:    "Senin",
		time.Tuesday:   "Selasa",
		time.Wednesday: "Rabu",
		time.Thursday:  "Kamis",
		time.Friday:    "Jumat",
		time.Saturday:  "Sabtu",
	}

	resp.Date = dateISO
	resp.DayName = dayNamesID[d.Weekday()]
	resp.FormattedDate = fmt.Sprintf("%s, %s", resp.DayName, d.Format("02 January 2006"))
	resp.IsPhysicalPresent = len(physical) > 0
	resp.IsHoliday = ph != nil
	if ph != nil {
		resp.HolidayName = &ph.Name
	}
	resp.IsWeekend = d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
	resp.TotalTaps = len(physical)
	resp.Notes = notes
	resp.RawRecordsCount = len(records)

	if len(physical) > 0 {
		firstIn := physical[0]
		inStr := firstIn.AttendanceTime.In(utils.Location()).Format("15:04:05")
		resp.FirstIn = &inStr
		resp.Device = firstIn.Device
		resp.IPAddress = firstIn.IPAddress

		if firstIn.Latitude != nil && firstIn.Longitude != nil {
			locName := "GPS"
			if firstIn.LocationName != nil && *firstIn.LocationName != "" {
				locName = *firstIn.LocationName
			}
			label := locName
			if firstIn.DistanceMeters != nil {
				label = fmt.Sprintf("%s (%dm)", locName, int(*firstIn.DistanceMeters+0.5))
			}
			coords := fmt.Sprintf("%.6f, %.6f", *firstIn.Latitude, *firstIn.Longitude)
			resp.Location = &label
			resp.LocationCoords = &coords
		} else if firstIn.LocationName != nil && *firstIn.LocationName != "" {
			resp.Location = firstIn.LocationName
		} else if firstIn.IPAddress != nil && *firstIn.IPAddress != "" {
			lbl := "IP: " + *firstIn.IPAddress
			resp.Location = &lbl
		}

		if len(physical) > 1 {
			lastOut := physical[len(physical)-1]
			outStr := lastOut.AttendanceTime.In(utils.Location()).Format("15:04:05")
			resp.LastOut = &outStr
		}
	}

	return &resp, nil
}

func (s *Service) generateAttendanceRecordsForLeaveTx(tx *gorm.DB, lr *LeaveRequest, deviceActor, clientIP string) error {
	now := utils.Now()
	nowStr := now.Format("2006-01-02 15:04:05")
	if clientIP == "" {
		clientIP = "127.0.0.1"
	}

	labels := map[string]string{
		CategoryCuti:             "Cuti",
		CategoryTukarPH:          "Tukar PH",
		CategoryPublicHoliday:    "Public Holiday",
		CategoryIzinTinggalTugas: "Izin: Izin Meninggalkan Tugas",
		CategoryCutiKhusus:       "Cuti: Cuti Khusus",
		CategoryIzinPulangCepat:  "Izin: Izin Pulang Cepat",
		CategoryIzinDatangTelat:  "Izin: Izin Datang Terlambat",
		CategorySakit:            "Sakit",
	}

	for _, item := range lr.Items {
		if item.Category == CategoryIzinPulangCepat || item.Category == CategoryIzinDatangTelat {
			if err := tx.Where("user_id = ? AND attendance_date BETWEEN ? AND ? AND attendance_time IS NULL",
				lr.UserID, item.StartDate.Format("2006-01-02"), item.EndDate.Format("2006-01-02")).
				Where("note LIKE ? OR note LIKE ?", "%Pulang Cepat%", "%Datang Terlambat%").
				Delete(&AttendanceRecord{}).Error; err != nil {
				return err
			}
			continue
		}

		notePrefix := labels[item.Category]
		if notePrefix == "" {
			notePrefix = "Cuti"
		}
		suffix := ""
		if item.Note != nil && strings.TrimSpace(*item.Note) != "" && item.Category != CategorySakit {
			suffix = fmt.Sprintf(" (%s)", strings.TrimSpace(*item.Note))
		}
		fullNote := notePrefix + suffix
		if strings.TrimSpace(lr.Reason) != "" {
			fullNote = fmt.Sprintf("%s%s: %s", notePrefix, suffix, lr.Reason)
		}

		for cur := dateOnly(item.StartDate); !cur.After(dateOnly(item.EndDate)); cur = cur.AddDate(0, 0, 1) {
			if cur.Weekday() == time.Sunday {
				continue
			}
			dateStr := cur.Format("2006-01-02")

			var existing AttendanceRecord
			err := tx.Where("user_id = ? AND attendance_date = ?", lr.UserID, dateStr).First(&existing).Error
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			payload := fmt.Sprintf("leave_request_id:%d|user_id:%d|attendance_date:%s|note:%s|signed_at:%s", lr.ID, lr.UserID, dateStr, fullNote, nowStr)
			mac := hmac.New(sha256.New, []byte(s.attendanceSecretKey))
			mac.Write([]byte(payload))
			signature := hex.EncodeToString(mac.Sum(nil))

			if errors.Is(err, gorm.ErrRecordNotFound) {
				att := AttendanceRecord{
					UserID:         lr.UserID,
					AttendanceDate: cur,
					AttendanceTime: nil,
					IPAddress:      &clientIP,
					Device:         &deviceActor,
					Signature:      &signature,
					SignedAt:       &now,
					Note:           &fullNote,
				}
				if err := tx.Create(&att).Error; err != nil {
					return err
				}
			} else if existing.AttendanceTime == nil {
				if err := tx.Model(&AttendanceRecord{}).Where("id = ?", existing.ID).Updates(map[string]any{
					"note":      fullNote,
					"device":    deviceActor,
					"signature": signature,
					"signed_at": now,
				}).Error; err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (s *Service) resolveHolidayReference(ctx context.Context, religion *string, requestedYear, currentYear int) ([]PublicHolidayDTO, int, []int, error) {
	years, err := s.repo.ListPublicHolidayYearsForUser(ctx, religion)
	if err != nil {
		return nil, 0, nil, err
	}

	hasCurrent := false
	for _, y := range years {
		if y == currentYear {
			hasCurrent = true
			break
		}
	}
	if !hasCurrent {
		years = append(years, currentYear)
		sort.Sort(sort.Reverse(sort.IntSlice(years)))
	}

	selectedYear := currentYear
	if requestedYear > 0 {
		for _, y := range years {
			if y == requestedYear {
				selectedYear = requestedYear
				break
			}
		}
	}

	rows, err := s.repo.ListPublicHolidaysForUserYear(ctx, religion, selectedYear)
	if err != nil {
		return nil, 0, nil, err
	}

	dtos := make([]PublicHolidayDTO, 0, len(rows))
	for _, h := range rows {
		dtos = append(dtos, PublicHolidayDTO{
			ID:          h.ID,
			Name:        h.Name,
			HolidayDate: h.HolidayDate.Format("2006-01-02"),
			Description: h.Description,
			Religion:    h.Religion,
		})
	}

	return dtos, selectedYear, years, nil
}

func toLeaveRequestDTO(lr *LeaveRequest, fallbackUser *StaffUser) LeaveRequestDTO {
	staff := lr.User
	if staff == nil {
		staff = fallbackUser
	}

	items := make([]LeaveRequestItemDTO, 0, len(lr.Items))
	for _, it := range lr.Items {
		items = append(items, LeaveRequestItemDTO{
			ID:        it.ID,
			StartDate: it.StartDate.Format("2006-01-02"),
			EndDate:   it.EndDate.Format("2006-01-02"),
			Category:  it.Category,
			DaysCount: int(it.DaysCount),
			Note:      it.Note,
		})
	}

	var medURL *string
	if lr.MedicalCertificatePath != nil && strings.TrimSpace(*lr.MedicalCertificatePath) != "" {
		u := "/storage/" + strings.TrimPrefix(*lr.MedicalCertificatePath, "/")
		medURL = &u
	}

	var approverName *string
	if lr.Approver != nil {
		approverName = &lr.Approver.Name
	}

	var actionAt *string
	if lr.ActionAt != nil {
		v := lr.ActionAt.In(utils.Location()).Format("02 Jan 2006, 15:04") + " WITA"
		actionAt = &v
	}

	dto := LeaveRequestDTO{
		ID:                    lr.ID,
		UserID:                lr.UserID,
		DepartmentID:          lr.DepartmentID,
		StartDate:             lr.StartDate.Format("2006-01-02"),
		EndDate:               lr.EndDate.Format("2006-01-02"),
		TotalDays:             int(lr.TotalDays),
		LeaveDays:             int(lr.LeaveDays),
		TukarOffDays:          int(lr.TukarOffDays),
		PublicHolidayDays:     int(lr.PublicHolidayDays),
		LeaveDutyDays:         int(lr.LeaveDutyDays),
		SpecialLeaveDays:      int(lr.SpecialLeaveDays),
		EarlyLeaveDays:        int(lr.EarlyLeaveDays),
		LateArrivalDays:       int(lr.LateArrivalDays),
		SickDays:              int(lr.SickDays),
		PaidDays:              int(lr.PaidDays),
		UnpaidDays:            int(lr.UnpaidDays),
		Reason:                lr.Reason,
		MedicalCertificateURL: medURL,
		Status:                lr.Status,
		StatusLabel:           statusLabelID(lr.Status),
		ApproverName:          approverName,
		ActionAt:              actionAt,
		ActionNote:            lr.ActionNote,
		CreatedAt:             lr.CreatedAt.In(utils.Location()).Format("02 Jan 2006, 15:04") + " WITA",
		Items:                 items,
	}

	if staff != nil {
		dto.UserName = staff.Name
		if staff.Department != nil {
			dto.UserDepartment = staff.Department.Name
		}
		if staff.Position != nil {
			dto.UserPosition = staff.Position.Name
		}
	}

	if lr.Status == StatusApproved {
		dto.PdfPayload = buildPdfPayload(lr, staff)
	}

	return dto
}

func buildPdfPayload(lr *LeaveRequest, staff *StaffUser) *PdfPayloadDTO {
	deptName := "-"
	if lr.Department != nil {
		deptName = lr.Department.Name
	} else if staff != nil && staff.Department != nil {
		deptName = staff.Department.Name
	}
	posName := "-"
	if staff != nil && staff.Position != nil {
		posName = staff.Position.Name
	}
	approverName := "Atasan / Sistem"
	if lr.Approver != nil {
		approverName = lr.Approver.Name
	}

	pdfItems := make([]PdfPayloadItemDTO, 0, len(lr.Items))
	for _, it := range lr.Items {
		s := it.StartDate.Format("02/01/2006")
		e := it.EndDate.Format("02/01/2006")
		period := s
		if s != e {
			period = s + " - " + e
		}
		note := "-"
		if it.Note != nil && strings.TrimSpace(*it.Note) != "" {
			note = *it.Note
		}
		pdfItems = append(pdfItems, PdfPayloadItemDTO{
			Category: it.Category,
			Period:   period,
			Days:     int(it.DaysCount),
			Note:     note,
		})
	}

	startFmt := lr.StartDate.Format("02 Jan 2006")
	endFmt := lr.EndDate.Format("02 Jan 2006")
	dateRange := startFmt
	if !lr.StartDate.Equal(lr.EndDate) {
		dateRange = startFmt + " s/d " + endFmt
	}

	actAt := "-"
	if lr.ActionAt != nil {
		actAt = lr.ActionAt.In(utils.Location()).Format("02 Jan 2006, 15:04") + " WITA"
	}
	actNote := "-"
	if lr.ActionNote != nil && strings.TrimSpace(*lr.ActionNote) != "" {
		actNote = *lr.ActionNote
	}

	staffName := "Staf"
	staffEmail := "-"
	if staff != nil {
		staffName = staff.Name
		staffEmail = staff.Email
	}

	return &PdfPayloadDTO{
		ID:                    lr.ID,
		DocNumber:             fmt.Sprintf("CUTI-%05d", lr.ID),
		StaffName:             staffName,
		StaffEmail:            staffEmail,
		Department:            deptName,
		Position:              posName,
		DateRange:             dateRange,
		StartDateISO:          lr.StartDate.Format("2006-01-02"),
		TotalDays:             int(lr.TotalDays),
		Reason:                lr.Reason,
		StatusLabel:           "DISETUJUI",
		ApproverName:          approverName,
		ActionAt:              actAt,
		ActionNote:            actNote,
		CreatedAt:             lr.CreatedAt.In(utils.Location()).Format("02 Jan 2006, 15:04") + " WITA",
		HasMedicalCertificate: lr.MedicalCertificatePath != nil && *lr.MedicalCertificatePath != "",
		Items:                 pdfItems,
	}
}

func statusLabelID(status string) string {
	switch status {
	case StatusPending:
		return "Menunggu Leader"
	case StatusApproved:
		return "Disetujui"
	case StatusRejected:
		return "Ditolak"
	case StatusCancelled:
		return "Dibatalkan"
	default:
		return status
	}
}

func isValidCategory(cat string) bool {
	for _, valid := range ValidCategories {
		if cat == valid {
			return true
		}
	}
	return false
}

func gapIsOnlySundays(fromInclusive, toExclusive time.Time) bool {
	for cur := dateOnly(fromInclusive); cur.Before(dateOnly(toExclusive)); cur = cur.AddDate(0, 0, 1) {
		if cur.Weekday() != time.Sunday {
			return false
		}
	}
	return true
}

func parseDateOnly(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", strings.TrimSpace(s), utils.Location())
}

func dateOnly(t time.Time) time.Time {
	loc := utils.Location()
	inLoc := t.In(loc)
	return time.Date(inLoc.Year(), inLoc.Month(), inLoc.Day(), 0, 0, 0, 0, loc)
}
