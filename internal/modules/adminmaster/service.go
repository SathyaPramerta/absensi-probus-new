package adminmaster

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/probus/absensi-probus-v2/pkg/database"
	"github.com/probus/absensi-probus-v2/pkg/utils"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

const (
	SettingWFHMode   = "wfh_mode_enabled"
	SettingLocalMode = "local_mode_enabled"
)

type ValidationError struct {
	Status  int
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// --- Departments ---

func (s *Service) ListDepartments(ctx context.Context) ([]Department, error) {
	return s.repo.ListDepartments(ctx)
}

func (s *Service) CreateDepartment(ctx context.Context, name string) (*Department, error) {
	n := strings.TrimSpace(name)
	if n == "" {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama departemen wajib diisi."}
	}
	if len([]rune(n)) > 100 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama departemen maksimal 100 karakter."}
	}
	exists, err := s.repo.DepartmentNameExists(ctx, n, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama departemen sudah terdaftar."}
	}
	d := &Department{Name: n}
	if err := s.repo.DB().WithContext(ctx).Create(d).Error; err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) UpdateDepartment(ctx context.Context, id uint, name string) (*Department, error) {
	var d Department
	if err := s.repo.DB().WithContext(ctx).First(&d, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Departemen tidak ditemukan."}
		}
		return nil, err
	}
	n := strings.TrimSpace(name)
	if n == "" {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama departemen wajib diisi."}
	}
	if len([]rune(n)) > 100 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama departemen maksimal 100 karakter."}
	}
	exists, err := s.repo.DepartmentNameExists(ctx, n, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama departemen sudah terdaftar."}
	}
	d.Name = n
	if err := s.repo.DB().WithContext(ctx).Save(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Service) DeleteDepartment(ctx context.Context, id uint) error {
	var d Department
	if err := s.repo.DB().WithContext(ctx).First(&d, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Departemen tidak ditemukan."}
		}
		return err
	}
	hasUsers, err := s.repo.DepartmentHasUsers(ctx, id)
	if err != nil {
		return err
	}
	if hasUsers {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Departemen tidak dapat dihapus karena masih memiliki staff."}
	}
	return s.repo.DB().WithContext(ctx).Delete(&d).Error
}

// --- Positions ---

func (s *Service) ListPositions(ctx context.Context) ([]Position, error) {
	return s.repo.ListPositions(ctx)
}

func (s *Service) CreatePosition(ctx context.Context, name string, isLeader bool) (*Position, error) {
	n := strings.TrimSpace(name)
	if n == "" {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama jabatan wajib diisi."}
	}
	if len([]rune(n)) > 100 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama jabatan maksimal 100 karakter."}
	}
	exists, err := s.repo.PositionNameExists(ctx, n, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama jabatan sudah terdaftar."}
	}
	p := &Position{Name: n, IsLeader: database.TinyBool(isLeader)}
	if err := s.repo.DB().WithContext(ctx).Create(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) UpdatePosition(ctx context.Context, id uint, name string, isLeader bool) (*Position, error) {
	var p Position
	if err := s.repo.DB().WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Jabatan tidak ditemukan."}
		}
		return nil, err
	}
	n := strings.TrimSpace(name)
	if n == "" {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama jabatan wajib diisi."}
	}
	if len([]rune(n)) > 100 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama jabatan maksimal 100 karakter."}
	}
	exists, err := s.repo.PositionNameExists(ctx, n, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama jabatan sudah terdaftar."}
	}
	p.Name = n
	p.IsLeader = database.TinyBool(isLeader)
	if err := s.repo.DB().WithContext(ctx).Save(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Service) DeletePosition(ctx context.Context, id uint) error {
	var p Position
	if err := s.repo.DB().WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Jabatan tidak ditemukan."}
		}
		return err
	}
	hasUsers, err := s.repo.PositionHasUsers(ctx, id)
	if err != nil {
		return err
	}
	if hasUsers {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Jabatan tidak dapat dihapus karena masih memiliki staff."}
	}
	return s.repo.DB().WithContext(ctx).Delete(&p).Error
}

// --- Work Schedules ---

type WorkScheduleDayInput struct {
	DayOfWeek    int    `json:"day_of_week"`
	IsWorkday    bool   `json:"is_workday"`
	CheckInTime  string `json:"check_in_time"`
	CheckOutTime string `json:"check_out_time"`
}

type WorkScheduleInput struct {
	Name string                 `json:"name"`
	Days []WorkScheduleDayInput `json:"days"`
}

func (s *Service) ListWorkSchedules(ctx context.Context) ([]WorkSchedule, error) {
	return s.repo.ListWorkSchedules(ctx)
}

func (s *Service) validateWorkScheduleInput(input WorkScheduleInput) (string, map[int]WorkScheduleDayInput, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 100 {
		return "", nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama jadwal kerja wajib diisi (maksimal 100 karakter)."}
	}
	if len(input.Days) == 0 {
		return "", nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Konfigurasi hari jadwal kerja wajib diisi."}
	}

	dayMap := make(map[int]WorkScheduleDayInput)
	for _, d := range input.Days {
		if d.DayOfWeek < 0 || d.DayOfWeek > 6 {
			continue
		}
		if d.IsWorkday {
			inStr := normalizeTimeString(d.CheckInTime)
			outStr := normalizeTimeString(d.CheckOutTime)
			if inStr == "" || outStr == "" {
				return "", nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Jam masuk dan jam pulang wajib diisi untuk hari kerja."}
			}
			inT, errIn := time.Parse("15:04:05", inStr)
			outT, errOut := time.Parse("15:04:05", outStr)
			if errIn != nil || errOut != nil {
				return "", nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format jam masuk/pulang harus HH:MM atau HH:MM:SS."}
			}
			if !outT.After(inT) {
				return "", nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Jam pulang harus setelah jam masuk."}
			}
			d.CheckInTime = inStr
			d.CheckOutTime = outStr
		} else {
			d.CheckInTime = "00:00:00"
			d.CheckOutTime = "00:00:00"
		}
		dayMap[d.DayOfWeek] = d
	}

	return name, dayMap, nil
}

func (s *Service) CreateWorkSchedule(ctx context.Context, input WorkScheduleInput) (*WorkSchedule, error) {
	name, dayMap, err := s.validateWorkScheduleInput(input)
	if err != nil {
		return nil, err
	}

	ws := &WorkSchedule{Name: name}
	err = s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ws).Error; err != nil {
			return err
		}
		for dow := 0; dow <= 6; dow++ {
			d := dayMap[dow]
			if !d.IsWorkday {
				d.CheckInTime = "00:00:00"
				d.CheckOutTime = "00:00:00"
			}
			row := WorkScheduleDay{
				WorkScheduleID: ws.ID,
				DayOfWeek:      int16(dow),
				CheckInTime:    d.CheckInTime,
				CheckOutTime:   d.CheckOutTime,
				IsWorkday:      database.TinyBool(d.IsWorkday),
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ws, nil
}

func (s *Service) UpdateWorkSchedule(ctx context.Context, id uint, input WorkScheduleInput) (*WorkSchedule, error) {
	var ws WorkSchedule
	if err := s.repo.DB().WithContext(ctx).First(&ws, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Jadwal kerja tidak ditemukan."}
		}
		return nil, err
	}

	name, dayMap, err := s.validateWorkScheduleInput(input)
	if err != nil {
		return nil, err
	}

	err = s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&ws).Update("name", name).Error; err != nil {
			return err
		}
		for dow := 0; dow <= 6; dow++ {
			d := dayMap[dow]
			if !d.IsWorkday {
				d.CheckInTime = "00:00:00"
				d.CheckOutTime = "00:00:00"
			}
			var existing WorkScheduleDay
			findErr := tx.Where("work_schedule_id = ? AND day_of_week = ?", ws.ID, dow).First(&existing).Error
			if errors.Is(findErr, gorm.ErrRecordNotFound) {
				row := WorkScheduleDay{
					WorkScheduleID: ws.ID,
					DayOfWeek:      int16(dow),
					CheckInTime:    d.CheckInTime,
					CheckOutTime:   d.CheckOutTime,
					IsWorkday:      database.TinyBool(d.IsWorkday),
				}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			} else if findErr != nil {
				return findErr
			} else {
				if err := tx.Model(&WorkScheduleDay{}).Where("id = ?", existing.ID).Updates(map[string]any{
					"check_in_time":  d.CheckInTime,
					"check_out_time": d.CheckOutTime,
					"is_workday":     database.TinyBool(d.IsWorkday),
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &ws, nil
}

func (s *Service) DeleteWorkSchedule(ctx context.Context, id uint) error {
	var ws WorkSchedule
	if err := s.repo.DB().WithContext(ctx).First(&ws, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Jadwal kerja tidak ditemukan."}
		}
		return err
	}
	return s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("work_schedule_id = ?", id).Delete(&WorkScheduleDay{}).Error; err != nil {
			return err
		}
		return tx.Delete(&ws).Error
	})
}

// --- Users ---

type UserInput struct {
	Name                   string  `json:"name"`
	Email                  string  `json:"email"`
	Religion               *string `json:"religion"`
	DepartmentID           uint    `json:"department_id"`
	PositionID             uint    `json:"position_id"`
	WorkScheduleID         *uint   `json:"work_schedule_id"`
	JoinDate               string  `json:"join_date"`
	OfficialDate           *string `json:"official_date"`
	LeaveQuotaOverride     *int    `json:"leave_quota_override"`
	LeaveQuotaOverrideYear *int    `json:"leave_quota_override_year"`
	IsActive               *bool   `json:"is_active"`
}

type StaffUserDTO struct {
	ID                     uint    `json:"id"`
	Name                   string  `json:"name"`
	Email                  string  `json:"email"`
	Religion               *string `json:"religion"`
	DepartmentID           uint    `json:"department_id"`
	DepartmentName         string  `json:"department_name"`
	PositionID             uint    `json:"position_id"`
	PositionName           string  `json:"position_name"`
	IsLeader               bool    `json:"is_leader"`
	WorkScheduleID         *uint   `json:"work_schedule_id"`
	WorkScheduleName       *string `json:"work_schedule_name"`
	JoinDate               *string `json:"join_date"`
	OfficialDate           *string `json:"official_date"`
	LeaveQuotaOverride     *int16  `json:"leave_quota_override"`
	LeaveQuotaOverrideYear *int16  `json:"leave_quota_override_year"`
	IsActive               bool    `json:"is_active"`
}

type UsersListResponse struct {
	Users       []StaffUserDTO `json:"users"`
	Departments []Department   `json:"departments"`
	Positions   []Position     `json:"positions"`
	Schedules   []WorkSchedule `json:"schedules"`
	Religions   []string       `json:"religions"`
	Page        int            `json:"page"`
	Limit       int            `json:"limit"`
	TotalRows   int64          `json:"total_rows"`
	TotalPages  int            `json:"total_pages"`
}

func (s *Service) ListUsers(ctx context.Context, search string, page int) (*UsersListResponse, error) {
	if page < 1 {
		page = 1
	}
	const limit = 10

	users, total, err := s.repo.ListUsers(ctx, search, page, limit)
	if err != nil {
		return nil, err
	}

	depts, err := s.repo.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}
	positions, err := s.repo.ListPositions(ctx)
	if err != nil {
		return nil, err
	}
	var schedules []WorkSchedule
	if err := s.repo.DB().WithContext(ctx).Order("name ASC").Find(&schedules).Error; err != nil {
		return nil, err
	}

	dtos := make([]StaffUserDTO, 0, len(users))
	for _, u := range users {
		dtos = append(dtos, toStaffUserDTO(u))
	}

	return &UsersListResponse{
		Users:       dtos,
		Departments: depts,
		Positions:   positions,
		Schedules:   schedules,
		Religions:   DefaultReligions,
		Page:        page,
		Limit:       limit,
		TotalRows:   total,
		TotalPages:  int((total + limit - 1) / limit),
	}, nil
}

func (s *Service) validateUserInput(ctx context.Context, input UserInput, excludeID uint) (*StaffUser, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.TrimSpace(input.Email)
	if name == "" || len([]rune(name)) > 255 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama staff wajib diisi (maksimal 255 karakter)."}
	}
	if email == "" || !strings.Contains(email, "@") || len([]rune(email)) > 255 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format email tidak valid."}
	}
	emailExists, err := s.repo.UserEmailExists(ctx, email, excludeID)
	if err != nil {
		return nil, err
	}
	if emailExists {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Email sudah terdaftar."}
	}
	if input.DepartmentID == 0 || input.PositionID == 0 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Departemen dan jabatan wajib dipilih."}
	}

	joinT, errJoin := time.ParseInLocation("2006-01-02", strings.TrimSpace(input.JoinDate), utils.Location())
	if errJoin != nil {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tanggal masuk kerja (join_date) wajib diisi dengan format YYYY-MM-DD."}
	}

	var officialPtr *time.Time
	if input.OfficialDate != nil && strings.TrimSpace(*input.OfficialDate) != "" {
		offT, errOff := time.ParseInLocation("2006-01-02", strings.TrimSpace(*input.OfficialDate), utils.Location())
		if errOff != nil {
			return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format official_date tidak valid (YYYY-MM-DD)."}
		}
		if offT.Before(joinT) {
			return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tanggal resmi (official_date) harus sama atau setelah tanggal masuk."}
		}
		officialPtr = &offT
	}

	var relPtr *string
	if input.Religion != nil && strings.TrimSpace(*input.Religion) != "" {
		r := strings.TrimSpace(*input.Religion)
		if len([]rune(r)) > 15 {
			return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Agama maksimal 15 karakter."}
		}
		relPtr = &r
	}

	var quotaOverride *int16
	if input.LeaveQuotaOverride != nil {
		if *input.LeaveQuotaOverride < 0 || *input.LeaveQuotaOverride > 50 {
			return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Override kuota cuti harus antara 0 sampai 50."}
		}
		v := int16(*input.LeaveQuotaOverride)
		quotaOverride = &v
	}

	var quotaYear *int16
	if input.LeaveQuotaOverrideYear != nil {
		if *input.LeaveQuotaOverrideYear < 2020 || *input.LeaveQuotaOverrideYear > 2100 {
			return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tahun override kuota cuti harus antara 2020 sampai 2100."}
		}
		v := int16(*input.LeaveQuotaOverrideYear)
		quotaYear = &v
	}

	return &StaffUser{
		Name:                   name,
		Email:                  email,
		Religion:               relPtr,
		DepartmentID:           input.DepartmentID,
		PositionID:             input.PositionID,
		WorkScheduleID:         input.WorkScheduleID,
		JoinDate:               &joinT,
		OfficialDate:           officialPtr,
		LeaveQuotaOverride:     quotaOverride,
		LeaveQuotaOverrideYear: quotaYear,
	}, nil
}

func (s *Service) CreateUser(ctx context.Context, input UserInput) (*StaffUser, error) {
	u, err := s.validateUserInput(ctx, input, 0)
	if err != nil {
		return nil, err
	}
	hashedPIN, err := utils.HashPassword("123456")
	if err != nil {
		return nil, err
	}
	u.PIN = hashedPIN
	u.IsActive = database.TinyBool(true)

	if err := s.repo.DB().WithContext(ctx).Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) UpdateUser(ctx context.Context, id uint, input UserInput) (*StaffUser, error) {
	var existing StaffUser
	if err := s.repo.DB().WithContext(ctx).First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Staff tidak ditemukan."}
		}
		return nil, err
	}
	validated, err := s.validateUserInput(ctx, input, id)
	if err != nil {
		return nil, err
	}

	isActive := existing.IsActive
	if input.IsActive != nil {
		isActive = database.TinyBool(*input.IsActive)
	}

	if err := s.repo.DB().WithContext(ctx).Model(&StaffUser{}).Where("id = ?", id).Updates(map[string]any{
		"name":                      validated.Name,
		"email":                     validated.Email,
		"religion":                  validated.Religion,
		"department_id":             validated.DepartmentID,
		"position_id":               validated.PositionID,
		"work_schedule_id":          validated.WorkScheduleID,
		"join_date":                 validated.JoinDate,
		"official_date":             validated.OfficialDate,
		"leave_quota_override":      validated.LeaveQuotaOverride,
		"leave_quota_override_year": validated.LeaveQuotaOverrideYear,
		"is_active":                 isActive,
	}).Error; err != nil {
		return nil, err
	}
	return validated, nil
}

func (s *Service) ResetUserPIN(ctx context.Context, id uint) (string, error) {
	var u StaffUser
	if err := s.repo.DB().WithContext(ctx).First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", &ValidationError{Status: http.StatusNotFound, Message: "Staff tidak ditemukan."}
		}
		return "", err
	}
	hashed, err := utils.HashPassword("123456")
	if err != nil {
		return "", err
	}
	if err := s.repo.DB().WithContext(ctx).Model(&StaffUser{}).Where("id = ?", id).Update("pin", hashed).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("PIN untuk staff %s berhasil di-reset menjadi 123456.", u.Name), nil
}

func (s *Service) DeleteUser(ctx context.Context, id uint) error {
	var u StaffUser
	if err := s.repo.DB().WithContext(ctx).First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Staff tidak ditemukan."}
		}
		return err
	}
	now := utils.Now()
	hasAtt, err := s.repo.UserHasAttendanceInMonth(ctx, id, now.Year(), int(now.Month()))
	if err != nil {
		return err
	}
	if hasAtt {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "staff tidak bisa dihapus karena sudah memiliki riwayat presensi di bulan ini."}
	}
	return s.repo.DB().WithContext(ctx).Delete(&u).Error
}

// --- Office Reminders ---

type ReminderInput struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	IsActive bool   `json:"is_active"`
}

func (s *Service) ListReminders(ctx context.Context) ([]OfficeReminder, error) {
	return s.repo.ListReminders(ctx)
}

func (s *Service) CreateReminder(ctx context.Context, input ReminderInput) (*OfficeReminder, error) {
	title := strings.TrimSpace(input.Title)
	content := strings.TrimSpace(input.Content)
	if title == "" || len([]rune(title)) > 255 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Judul pengumuman wajib diisi (maksimal 255 karakter)."}
	}
	if content == "" {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Isi pengumuman wajib diisi."}
	}
	r := &OfficeReminder{
		Title:    title,
		Content:  content,
		IsActive: database.TinyBool(input.IsActive),
	}
	if err := s.repo.DB().WithContext(ctx).Create(r).Error; err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) UpdateReminder(ctx context.Context, id uint, input ReminderInput) (*OfficeReminder, error) {
	var r OfficeReminder
	if err := s.repo.DB().WithContext(ctx).First(&r, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Pengumuman tidak ditemukan."}
		}
		return nil, err
	}
	title := strings.TrimSpace(input.Title)
	content := strings.TrimSpace(input.Content)
	if title == "" || len([]rune(title)) > 255 {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Judul pengumuman wajib diisi (maksimal 255 karakter)."}
	}
	if content == "" {
		return nil, &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Isi pengumuman wajib diisi."}
	}
	r.Title = title
	r.Content = content
	r.IsActive = database.TinyBool(input.IsActive)
	if err := s.repo.DB().WithContext(ctx).Save(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Service) DeleteReminder(ctx context.Context, id uint) error {
	var r OfficeReminder
	if err := s.repo.DB().WithContext(ctx).First(&r, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Pengumuman tidak ditemukan."}
		}
		return err
	}
	return s.repo.DB().WithContext(ctx).Delete(&r).Error
}

// --- Office Locations & Mode Toggles ---

type OfficeLocationInput struct {
	Name              string  `json:"name"`
	Latitude          float64 `json:"latitude"`
	Longitude         float64 `json:"longitude"`
	RadiusMeters      int     `json:"radius_meters"`
	MaxAccuracyMeters *int    `json:"max_accuracy_meters"`
	IsActive          bool    `json:"is_active"`
}

type OfficeLocationsResponse struct {
	Locations   []OfficeLocation `json:"locations"`
	IsWFHMode   bool             `json:"is_wfh_mode"`
	IsLocalMode bool             `json:"is_local_mode"`
}

func (s *Service) ListOfficeLocations(ctx context.Context) (*OfficeLocationsResponse, error) {
	locs, err := s.repo.ListOfficeLocations(ctx)
	if err != nil {
		return nil, err
	}
	isLocal, err := s.repo.GetSettingBool(ctx, SettingLocalMode)
	if err != nil {
		return nil, err
	}
	wfhRaw, err := s.repo.GetSettingBool(ctx, SettingWFHMode)
	if err != nil {
		return nil, err
	}
	return &OfficeLocationsResponse{
		Locations:   locs,
		IsWFHMode:   !isLocal && wfhRaw,
		IsLocalMode: isLocal,
	}, nil
}

func validateLocationInput(input OfficeLocationInput) error {
	if strings.TrimSpace(input.Name) == "" || len([]rune(strings.TrimSpace(input.Name))) > 255 {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Nama lokasi wajib diisi."}
	}
	if input.Latitude < -90 || input.Latitude > 90 {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Latitude harus di antara -90 sampai 90."}
	}
	if input.Longitude < -180 || input.Longitude > 180 {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Longitude harus di antara -180 sampai 180."}
	}
	if input.RadiusMeters < 10 || input.RadiusMeters > 50000 {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Radius jangkauan harus antara 10 sampai 50.000 meter."}
	}
	if input.MaxAccuracyMeters != nil && (*input.MaxAccuracyMeters < 10 || *input.MaxAccuracyMeters > 10000) {
		return &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Batas akurasi GPS harus antara 10 sampai 10.000 meter."}
	}
	return nil
}

func (s *Service) CreateOfficeLocation(ctx context.Context, input OfficeLocationInput) (*OfficeLocation, error) {
	if err := validateLocationInput(input); err != nil {
		return nil, err
	}
	loc := &OfficeLocation{
		Name:              strings.TrimSpace(input.Name),
		Latitude:          input.Latitude,
		Longitude:         input.Longitude,
		RadiusMeters:      input.RadiusMeters,
		MaxAccuracyMeters: input.MaxAccuracyMeters,
		IsActive:          database.TinyBool(input.IsActive),
	}
	if err := s.repo.DB().WithContext(ctx).Create(loc).Error; err != nil {
		return nil, err
	}
	return loc, nil
}

func (s *Service) UpdateOfficeLocation(ctx context.Context, id uint, input OfficeLocationInput) (*OfficeLocation, error) {
	var loc OfficeLocation
	if err := s.repo.DB().WithContext(ctx).First(&loc, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Lokasi kantor tidak ditemukan."}
		}
		return nil, err
	}
	if err := validateLocationInput(input); err != nil {
		return nil, err
	}
	loc.Name = strings.TrimSpace(input.Name)
	loc.Latitude = input.Latitude
	loc.Longitude = input.Longitude
	loc.RadiusMeters = input.RadiusMeters
	loc.MaxAccuracyMeters = input.MaxAccuracyMeters
	loc.IsActive = database.TinyBool(input.IsActive)
	if err := s.repo.DB().WithContext(ctx).Save(&loc).Error; err != nil {
		return nil, err
	}
	return &loc, nil
}

func (s *Service) DeleteOfficeLocation(ctx context.Context, id uint) error {
	var loc OfficeLocation
	if err := s.repo.DB().WithContext(ctx).First(&loc, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Lokasi kantor tidak ditemukan."}
		}
		return err
	}
	return s.repo.DB().WithContext(ctx).Delete(&loc).Error
}

func (s *Service) ToggleWFH(ctx context.Context) (string, error) {
	curWFH, err := s.repo.GetSettingBool(ctx, SettingWFHMode)
	if err != nil {
		return "", err
	}
	wasLocal, err := s.repo.GetSettingBool(ctx, SettingLocalMode)
	if err != nil {
		return "", err
	}
	newState := !curWFH
	val := "0"
	if newState {
		val = "1"
	}
	if err := s.repo.SetSettingValue(ctx, SettingWFHMode, val); err != nil {
		return "", err
	}
	if newState && wasLocal {
		if err := s.repo.SetSettingValue(ctx, SettingLocalMode, "0"); err != nil {
			return "", err
		}
	}
	if newState {
		extra := ""
		if wasLocal {
			extra = " (Mode Local otomatis dinonaktifkan)"
		}
		return "Mode WFH diaktifkan" + extra + ". Presensi staf kini berdasarkan jadwal kerja tanpa validasi GPS.", nil
	}
	return "Mode WFH dinonaktifkan. Presensi staf kembali menggunakan validasi radius GPS kantor.", nil
}

func (s *Service) ToggleLocal(ctx context.Context) (string, error) {
	curLocal, err := s.repo.GetSettingBool(ctx, SettingLocalMode)
	if err != nil {
		return "", err
	}
	wasWFH, err := s.repo.GetSettingBool(ctx, SettingWFHMode)
	if err != nil {
		return "", err
	}
	newState := !curLocal
	val := "0"
	if newState {
		val = "1"
	}
	if err := s.repo.SetSettingValue(ctx, SettingLocalMode, val); err != nil {
		return "", err
	}
	if newState && wasWFH {
		if err := s.repo.SetSettingValue(ctx, SettingWFHMode, "0"); err != nil {
			return "", err
		}
	}
	if newState {
		extra := ""
		if wasWFH {
			extra = " (Mode WFH otomatis dinonaktifkan)"
		}
		return "Mode Local diaktifkan" + extra + ". Presensi staf kini tanpa validasi GPS dan tanpa batasan waktu jadwal kerja.", nil
	}
	return "Mode Local dinonaktifkan. Presensi staf kembali menggunakan validasi radius GPS kantor.", nil
}

// --- Public Holidays & Bulk/Excel ---

type PublicHolidayDTO struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	HolidayDate string  `json:"holiday_date"`
	Description *string `json:"description"`
	Religion    *string `json:"religion"`
}

type PublicHolidayInput struct {
	Name        string  `json:"name"`
	HolidayDate string  `json:"holiday_date"`
	Religion    *string `json:"religion"`
	Description *string `json:"description"`
}

type PublicHolidaysListResponse struct {
	Holidays           []PublicHolidayDTO `json:"holidays"`
	Year               int                `json:"year"`
	Religion           string             `json:"religion"`
	AvailableYears     []int              `json:"available_years"`
	AvailableReligions []string           `json:"available_religions"`
	Page               int                `json:"page"`
	Limit              int                `json:"limit"`
	TotalRows          int64              `json:"total_rows"`
	TotalPages         int                `json:"total_pages"`
}

type BulkHolidayRowInput struct {
	HolidayDate string `json:"holiday_date"`
	Name        string `json:"name"`
	Religion    string `json:"religion"`
	Description string `json:"description"`
}

type BulkHolidayInput struct {
	Holidays       []BulkHolidayRowInput `json:"holidays"`
	SkipDuplicates bool                  `json:"skip_duplicates"`
}

type parsedHolidayRow struct {
	HolidayDate time.Time
	DateStr     string
	Name        string
	Religion    *string
	Description *string
}

func (s *Service) ListPublicHolidays(ctx context.Context, year int, religion, search string, page int) (*PublicHolidaysListResponse, error) {
	if year == 0 {
		year = utils.Now().Year()
	}
	if page < 1 {
		page = 1
	}
	const limit = 15

	rows, total, err := s.repo.ListPublicHolidays(ctx, year, religion, search, page, limit)
	if err != nil {
		return nil, err
	}

	years, err := s.repo.ListPublicHolidayYears(ctx)
	if err != nil {
		return nil, err
	}
	currentYear := utils.Now().Year()
	hasCurr := false
	for _, y := range years {
		if y == currentYear {
			hasCurr = true
			break
		}
	}
	if !hasCurr {
		years = append(years, currentYear)
		sort.Sort(sort.Reverse(sort.IntSlice(years)))
	}

	dbRels, err := s.repo.ListPublicHolidayReligions(ctx)
	if err != nil {
		return nil, err
	}
	religions := mergeUniqueStrings(DefaultReligions, dbRels)

	dtos := make([]PublicHolidayDTO, 0, len(rows))
	for _, r := range rows {
		dtos = append(dtos, PublicHolidayDTO{
			ID:          r.ID,
			Name:        r.Name,
			HolidayDate: r.HolidayDate.Format("2006-01-02"),
			Description: r.Description,
			Religion:    r.Religion,
		})
	}

	return &PublicHolidaysListResponse{
		Holidays:           dtos,
		Year:               year,
		Religion:           religion,
		AvailableYears:     years,
		AvailableReligions: religions,
		Page:               page,
		Limit:              limit,
		TotalRows:          total,
		TotalPages:         int((total + limit - 1) / limit),
	}, nil
}

func (s *Service) CreatePublicHoliday(ctx context.Context, input PublicHolidayInput) (*PublicHolidayDTO, error) {
	parsed, err := validateSingleHoliday(input)
	if err != nil {
		return nil, err
	}
	ph := &PublicHoliday{
		Name:        parsed.Name,
		HolidayDate: parsed.HolidayDate,
		Religion:    parsed.Religion,
		Description: parsed.Description,
	}
	if err := s.repo.DB().WithContext(ctx).Create(ph).Error; err != nil {
		return nil, err
	}
	return &PublicHolidayDTO{
		ID:          ph.ID,
		Name:        ph.Name,
		HolidayDate: ph.HolidayDate.Format("2006-01-02"),
		Religion:    ph.Religion,
		Description: ph.Description,
	}, nil
}

func (s *Service) UpdatePublicHoliday(ctx context.Context, id uint, input PublicHolidayInput) (*PublicHolidayDTO, error) {
	var ph PublicHoliday
	if err := s.repo.DB().WithContext(ctx).First(&ph, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &ValidationError{Status: http.StatusNotFound, Message: "Hari libur tidak ditemukan."}
		}
		return nil, err
	}
	parsed, err := validateSingleHoliday(input)
	if err != nil {
		return nil, err
	}
	ph.Name = parsed.Name
	ph.HolidayDate = parsed.HolidayDate
	ph.Religion = parsed.Religion
	ph.Description = parsed.Description
	if err := s.repo.DB().WithContext(ctx).Save(&ph).Error; err != nil {
		return nil, err
	}
	return &PublicHolidayDTO{
		ID:          ph.ID,
		Name:        ph.Name,
		HolidayDate: ph.HolidayDate.Format("2006-01-02"),
		Religion:    ph.Religion,
		Description: ph.Description,
	}, nil
}

func (s *Service) DeletePublicHoliday(ctx context.Context, id uint) error {
	var ph PublicHoliday
	if err := s.repo.DB().WithContext(ctx).First(&ph, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ValidationError{Status: http.StatusNotFound, Message: "Hari libur tidak ditemukan."}
		}
		return err
	}
	return s.repo.DB().WithContext(ctx).Delete(&ph).Error
}

func BuildPublicHolidayTemplateExcel() ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	rows := [][]any{
		{"holiday_date", "name", "religion", "description"},
		{"2026-01-01", "Tahun Baru Masehi 2026", "", "Libur Nasional"},
		{"2026-03-19", "Hari Suci Nyepi Tahun Baru Saka 1948", "Hindu", "Hari Raya Umat Hindu"},
		{"2026-03-21", "Hari Raya Idul Fitri 1447 H", "Islam", "Hari Raya Umat Islam"},
	}
	for idx, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, idx+1)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return nil, err
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Service) BulkInsertHolidays(ctx context.Context, input BulkHolidayInput) (string, error) {
	if len(input.Holidays) == 0 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Minimal harus ada 1 baris data hari libur."}
	}
	if len(input.Holidays) > 500 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Maksimal 500 baris per sekali simpan."}
	}

	parsed := make([]parsedHolidayRow, 0, len(input.Holidays))
	for idx, r := range input.Holidays {
		rawDate := strings.TrimSpace(r.HolidayDate)
		rawName := strings.TrimSpace(r.Name)
		rawRel := strings.TrimSpace(r.Religion)
		rawDesc := strings.TrimSpace(r.Description)
		if rawDate == "" && rawName == "" && rawRel == "" && rawDesc == "" {
			continue
		}
		row, err := validateHolidayRow(rawDate, rawName, rawRel, rawDesc, idx+1)
		if err != nil {
			return "", err
		}
		parsed = append(parsed, row)
	}

	if len(parsed) == 0 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tidak ada baris hari libur yang diisi."}
	}

	return s.insertHolidayRows(ctx, parsed, input.SkipDuplicates)
}

func (s *Service) BulkImportHolidayFile(ctx context.Context, filename string, content []byte, skipDuplicates bool) (string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	var rawRows [][]string
	var err error

	switch ext {
	case ".xlsx", ".xls":
		rawRows, err = readExcelRows(content)
	case ".csv", ".txt":
		rawRows, err = readCSVRows(content)
	default:
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Format file harus berupa .xlsx atau .csv."}
	}
	if err != nil {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Gagal membaca file spreadsheet. Pastikan file tidak rusak dan sesuai template."}
	}

	parsed, err := ParseSpreadsheetRows(rawRows)
	if err != nil {
		return "", err
	}
	if len(parsed) == 0 {
		return "", &ValidationError{Status: http.StatusUnprocessableEntity, Message: "Tidak ada baris data hari libur yang ditemukan di dalam file."}
	}

	return s.insertHolidayRows(ctx, parsed, skipDuplicates)
}

func ParseSpreadsheetRows(rawRows [][]string) ([]parsedHolidayRow, error) {
	nonEmpty := make([][]string, 0, len(rawRows))
	for _, r := range rawRows {
		hasContent := false
		for _, cell := range r {
			if strings.TrimSpace(cell) != "" {
				hasContent = true
				break
			}
		}
		if hasContent {
			nonEmpty = append(nonEmpty, r)
		}
	}
	if len(nonEmpty) == 0 {
		return nil, nil
	}

	colDate, colName, colRel, colDesc := 0, 1, 2, 3
	startIdx := 0

	if d, n, rel, desc, ok := detectHeaderColumns(nonEmpty[0]); ok {
		colDate, colName, colRel, colDesc = d, n, rel, desc
		startIdx = 1
	}

	parsed := make([]parsedHolidayRow, 0, len(nonEmpty))
	for i := startIdx; i < len(nonEmpty); i++ {
		cells := nonEmpty[i]
		getCell := func(idx int) string {
			if idx < 0 || idx >= len(cells) {
				return ""
			}
			return strings.TrimSpace(cells[idx])
		}
		row, err := validateHolidayRow(getCell(colDate), getCell(colName), getCell(colRel), getCell(colDesc), i+1)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, row)
	}
	return parsed, nil
}

func detectHeaderColumns(header []string) (int, int, int, int, bool) {
	dateIdx, nameIdx, relIdx, descIdx := -1, -1, -1, -1
	inList := func(val string, list []string) bool {
		for _, item := range list {
			if val == item {
				return true
			}
		}
		return false
	}
	for idx, cell := range header {
		lbl := strings.ToLower(strings.TrimSpace(cell))
		switch {
		case dateIdx == -1 && inList(lbl, []string{"holiday_date", "tanggal", "tanggal_libur", "tgl", "date"}):
			dateIdx = idx
		case nameIdx == -1 && inList(lbl, []string{"name", "nama", "nama_hari_libur", "hari_libur", "libur", "keterangan_libur"}):
			nameIdx = idx
		case relIdx == -1 && inList(lbl, []string{"religion", "agama"}):
			relIdx = idx
		case descIdx == -1 && inList(lbl, []string{"description", "keterangan", "catatan", "deskripsi", "note"}):
			descIdx = idx
		}
	}
	if dateIdx != -1 && nameIdx != -1 {
		return dateIdx, nameIdx, relIdx, descIdx, true
	}
	return 0, 1, 2, 3, false
}

func validateSingleHoliday(input PublicHolidayInput) (parsedHolidayRow, error) {
	rel := ""
	if input.Religion != nil {
		rel = *input.Religion
	}
	desc := ""
	if input.Description != nil {
		desc = *input.Description
	}
	return validateHolidayRow(input.HolidayDate, input.Name, rel, desc, 1)
}

func validateHolidayRow(rawDate, rawName, rawReligion, rawDesc string, rowNum int) (parsedHolidayRow, error) {
	d, dateStr, ok := ParseHolidayDate(rawDate)
	if !ok {
		return parsedHolidayRow{}, &ValidationError{
			Status:  http.StatusUnprocessableEntity,
			Message: fmt.Sprintf("Baris %d: Format tanggal tidak valid ('%s'). Gunakan YYYY-MM-DD atau DD/MM/YYYY.", rowNum, strings.TrimSpace(rawDate)),
		}
	}
	name := strings.TrimSpace(rawName)
	if name == "" {
		return parsedHolidayRow{}, &ValidationError{
			Status:  http.StatusUnprocessableEntity,
			Message: fmt.Sprintf("Baris %d: Nama hari libur wajib diisi.", rowNum),
		}
	}
	if len([]rune(name)) > 150 {
		return parsedHolidayRow{}, &ValidationError{
			Status:  http.StatusUnprocessableEntity,
			Message: fmt.Sprintf("Baris %d: Nama hari libur maksimal 150 karakter.", rowNum),
		}
	}

	var relPtr *string
	relTrim := strings.TrimSpace(rawReligion)
	if relTrim != "" && relTrim != "-" {
		if len([]rune(relTrim)) > 10 {
			return parsedHolidayRow{}, &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: fmt.Sprintf("Baris %d: Nilai agama '%s' melebihi batas 10 karakter.", rowNum, relTrim),
			}
		}
		relPtr = &relTrim
	}

	var descPtr *string
	descTrim := strings.TrimSpace(rawDesc)
	if descTrim != "" {
		if len([]rune(descTrim)) > 500 {
			return parsedHolidayRow{}, &ValidationError{
				Status:  http.StatusUnprocessableEntity,
				Message: fmt.Sprintf("Baris %d: Keterangan maksimal 500 karakter.", rowNum),
			}
		}
		descPtr = &descTrim
	}

	return parsedHolidayRow{
		HolidayDate: d,
		DateStr:     dateStr,
		Name:        name,
		Religion:    relPtr,
		Description: descPtr,
	}, nil
}

var (
	reYYYYMMDD = regexp.MustCompile(`^(\d{4})[\/\-](\d{1,2})[\/\-](\d{1,2})$`)
	reDDMMYYYY = regexp.MustCompile(`^(\d{1,2})[\/\-](\d{1,2})[\/\-](\d{4})$`)
)

func ParseHolidayDate(raw string) (time.Time, string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, "", false
	}
	loc := utils.Location()

	if num, err := strconv.ParseFloat(s, 64); err == nil && num > 20000 && num < 90000 {
		if t, errEx := excelize.ExcelDateToTime(num, false); errEx == nil {
			d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
			return d, d.Format("2006-01-02"), true
		}
	}

	if m := reYYYYMMDD.FindStringSubmatch(s); len(m) == 4 {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		da, _ := strconv.Atoi(m[3])
		d := time.Date(y, time.Month(mo), da, 0, 0, 0, 0, loc)
		if d.Year() == y && int(d.Month()) == mo && d.Day() == da {
			return d, d.Format("2006-01-02"), true
		}
		return time.Time{}, "", false
	}

	if m := reDDMMYYYY.FindStringSubmatch(s); len(m) == 4 {
		da, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		y, _ := strconv.Atoi(m[3])
		d := time.Date(y, time.Month(mo), da, 0, 0, 0, 0, loc)
		if d.Year() == y && int(d.Month()) == mo && d.Day() == da {
			return d, d.Format("2006-01-02"), true
		}
		return time.Time{}, "", false
	}

	return time.Time{}, "", false
}

func (s *Service) insertHolidayRows(ctx context.Context, rows []parsedHolidayRow, skipDuplicates bool) (string, error) {
	existingKeys := make(map[string]bool)
	if skipDuplicates {
		dates := make([]string, 0, len(rows))
		dateSeen := make(map[string]bool)
		for _, r := range rows {
			if !dateSeen[r.DateStr] {
				dateSeen[r.DateStr] = true
				dates = append(dates, r.DateStr)
			}
		}
		var existing []PublicHoliday
		if err := s.repo.DB().WithContext(ctx).
			Where("holiday_date IN ?", dates).
			Find(&existing).Error; err != nil {
			return "", err
		}
		for _, ex := range existing {
			rel := ""
			if ex.Religion != nil {
				rel = strings.ToLower(strings.TrimSpace(*ex.Religion))
			}
			key := ex.HolidayDate.Format("2006-01-02") + "|" + strings.ToLower(strings.TrimSpace(ex.Name)) + "|" + rel
			existingKeys[key] = true
		}
	}

	toInsert := make([]PublicHoliday, 0, len(rows))
	skipped := 0
	for _, r := range rows {
		if skipDuplicates {
			rel := ""
			if r.Religion != nil {
				rel = strings.ToLower(strings.TrimSpace(*r.Religion))
			}
			key := r.DateStr + "|" + strings.ToLower(strings.TrimSpace(r.Name)) + "|" + rel
			if existingKeys[key] {
				skipped++
				continue
			}
			existingKeys[key] = true
		}
		toInsert = append(toInsert, PublicHoliday{
			HolidayDate: r.HolidayDate,
			Name:        r.Name,
			Religion:    r.Religion,
			Description: r.Description,
		})
	}

	if len(toInsert) > 0 {
		if err := s.repo.DB().WithContext(ctx).CreateInBatches(&toInsert, 100).Error; err != nil {
			return "", err
		}
	}

	if len(toInsert) == 0 && skipped > 0 {
		return fmt.Sprintf("Semua data (%d baris) sudah pernah terdaftar dan dilewati.", skipped), nil
	}
	msg := fmt.Sprintf("Berhasil menambahkan %d data hari libur.", len(toInsert))
	if skipped > 0 {
		msg += fmt.Sprintf(" (%d data duplikat dilewati)", skipped)
	}
	return msg, nil
}

func readExcelRows(content []byte) ([][]string, error) {
	f, err := excelize.OpenReader(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	sheet := f.GetSheetName(0)
	if sheet == "" {
		return nil, nil
	}
	return f.GetRows(sheet)
}

func readCSVRows(content []byte) ([][]string, error) {
	reader := csv.NewReader(bytes.NewReader(content))
	reader.FieldsPerRecord = -1
	var rows [][]string
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		rows = append(rows, rec)
	}
	return rows, nil
}

// --- Helpers ---

func toStaffUserDTO(u StaffUser) StaffUserDTO {
	dto := StaffUserDTO{
		ID:                     u.ID,
		Name:                   u.Name,
		Email:                  u.Email,
		Religion:               u.Religion,
		DepartmentID:           u.DepartmentID,
		PositionID:             u.PositionID,
		WorkScheduleID:         u.WorkScheduleID,
		LeaveQuotaOverride:     u.LeaveQuotaOverride,
		LeaveQuotaOverrideYear: u.LeaveQuotaOverrideYear,
		IsActive:               u.IsActive.Bool(),
	}
	if u.Department != nil {
		dto.DepartmentName = u.Department.Name
	}
	if u.Position != nil {
		dto.PositionName = u.Position.Name
		dto.IsLeader = u.Position.IsLeader.Bool()
	}
	if u.WorkSchedule != nil {
		dto.WorkScheduleName = &u.WorkSchedule.Name
	}
	if u.JoinDate != nil {
		s := u.JoinDate.Format("2006-01-02")
		dto.JoinDate = &s
	}
	if u.OfficialDate != nil {
		s := u.OfficialDate.Format("2006-01-02")
		dto.OfficialDate = &s
	}
	return dto
}

func normalizeTimeString(t string) string {
	s := strings.TrimSpace(t)
	if len(s) == 5 {
		return s + ":00"
	}
	return s
}

func mergeUniqueStrings(base, extra []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(base)+len(extra))
	for _, list := range [][]string{base, extra} {
		for _, v := range list {
			trimmed := strings.TrimSpace(v)
			if trimmed != "" && !seen[trimmed] {
				seen[trimmed] = true
				out = append(out, trimmed)
			}
		}
	}
	return out
}
