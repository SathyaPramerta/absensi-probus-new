package adminmaster

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("record not found")

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *gorm.DB {
	return r.db
}

// --- Departments ---

func (r *Repository) ListDepartments(ctx context.Context) ([]Department, error) {
	var depts []Department
	if err := r.db.WithContext(ctx).Order("name ASC").Find(&depts).Error; err != nil {
		return nil, err
	}
	var counts []struct {
		DepartmentID uint  `gorm:"column:department_id"`
		Cnt          int64 `gorm:"column:cnt"`
	}
	if err := r.db.WithContext(ctx).Model(&StaffUser{}).
		Select("department_id, COUNT(*) AS cnt").
		Group("department_id").
		Scan(&counts).Error; err != nil {
		return nil, err
	}
	countMap := make(map[uint]int64, len(counts))
	for _, c := range counts {
		countMap[c.DepartmentID] = c.Cnt
	}
	for i := range depts {
		depts[i].UsersCount = countMap[depts[i].ID]
	}
	return depts, nil
}

func (r *Repository) DepartmentNameExists(ctx context.Context, name string, excludeID uint) (bool, error) {
	var cnt int64
	q := r.db.WithContext(ctx).Model(&Department{}).Where("LOWER(name) = LOWER(?)", name)
	if excludeID > 0 {
		q = q.Where("id != ?", excludeID)
	}
	err := q.Count(&cnt).Error
	return cnt > 0, err
}

func (r *Repository) DepartmentHasUsers(ctx context.Context, id uint) (bool, error) {
	var cnt int64
	err := r.db.WithContext(ctx).Model(&StaffUser{}).Where("department_id = ?", id).Count(&cnt).Error
	return cnt > 0, err
}

// --- Positions ---

func (r *Repository) ListPositions(ctx context.Context) ([]Position, error) {
	var positions []Position
	if err := r.db.WithContext(ctx).Order("name ASC").Find(&positions).Error; err != nil {
		return nil, err
	}
	var counts []struct {
		PositionID uint  `gorm:"column:position_id"`
		Cnt        int64 `gorm:"column:cnt"`
	}
	if err := r.db.WithContext(ctx).Model(&StaffUser{}).
		Select("position_id, COUNT(*) AS cnt").
		Group("position_id").
		Scan(&counts).Error; err != nil {
		return nil, err
	}
	countMap := make(map[uint]int64, len(counts))
	for _, c := range counts {
		countMap[c.PositionID] = c.Cnt
	}
	for i := range positions {
		positions[i].UsersCount = countMap[positions[i].ID]
	}
	return positions, nil
}

func (r *Repository) PositionNameExists(ctx context.Context, name string, excludeID uint) (bool, error) {
	var cnt int64
	q := r.db.WithContext(ctx).Model(&Position{}).Where("LOWER(name) = LOWER(?)", name)
	if excludeID > 0 {
		q = q.Where("id != ?", excludeID)
	}
	err := q.Count(&cnt).Error
	return cnt > 0, err
}

func (r *Repository) PositionHasUsers(ctx context.Context, id uint) (bool, error) {
	var cnt int64
	err := r.db.WithContext(ctx).Model(&StaffUser{}).Where("position_id = ?", id).Count(&cnt).Error
	return cnt > 0, err
}

// --- Work Schedules ---

func (r *Repository) ListWorkSchedules(ctx context.Context) ([]WorkSchedule, error) {
	var schedules []WorkSchedule
	if err := r.db.WithContext(ctx).
		Preload("Days", func(db *gorm.DB) *gorm.DB {
			return db.Order("CASE WHEN day_of_week = 0 THEN 7 ELSE day_of_week END ASC")
		}).
		Order("id DESC").
		Find(&schedules).Error; err != nil {
		return nil, err
	}
	for i := range schedules {
		schedules[i].DaysCount = int64(len(schedules[i].Days))
	}
	return schedules, nil
}

// --- Users ---

func (r *Repository) ListUsers(ctx context.Context, search string, page, limit int) ([]StaffUser, int64, error) {
	q := r.db.WithContext(ctx).Model(&StaffUser{})
	if s := strings.TrimSpace(strings.ToLower(search)); s != "" {
		like := "%" + s + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ? OR LOWER(COALESCE(religion, '')) LIKE ?", like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []StaffUser
	fetchQ := r.db.WithContext(ctx).Model(&StaffUser{})
	if s := strings.TrimSpace(strings.ToLower(search)); s != "" {
		like := "%" + s + "%"
		fetchQ = fetchQ.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ? OR LOWER(COALESCE(religion, '')) LIKE ?", like, like, like)
	}
	err := fetchQ.
		Preload("Department").
		Preload("Position").
		Preload("WorkSchedule").
		Order("name ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&users).Error
	return users, total, err
}

func (r *Repository) UserEmailExists(ctx context.Context, email string, excludeID uint) (bool, error) {
	var cnt int64
	q := r.db.WithContext(ctx).Model(&StaffUser{}).Where("LOWER(email) = LOWER(?)", email)
	if excludeID > 0 {
		q = q.Where("id != ?", excludeID)
	}
	err := q.Count(&cnt).Error
	return cnt > 0, err
}

func (r *Repository) UserHasAttendanceInMonth(ctx context.Context, userID uint, year, month int) (bool, error) {
	var cnt int64
	err := r.db.WithContext(ctx).Model(&AttendanceRow{}).
		Where("user_id = ? AND EXTRACT(YEAR FROM attendance_date) = ? AND EXTRACT(MONTH FROM attendance_date) = ?", userID, year, month).
		Count(&cnt).Error
	return cnt > 0, err
}

// --- Reminders ---

func (r *Repository) ListReminders(ctx context.Context) ([]OfficeReminder, error) {
	var rows []OfficeReminder
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

// --- Office Locations & App Settings ---

func (r *Repository) ListOfficeLocations(ctx context.Context) ([]OfficeLocation, error) {
	var rows []OfficeLocation
	err := r.db.WithContext(ctx).Order("is_active DESC, name ASC").Find(&rows).Error
	return rows, err
}

func (r *Repository) GetSettingBool(ctx context.Context, key string) (bool, error) {
	var setting AppSetting
	err := r.db.WithContext(ctx).Where("key = ?", key).First(&setting).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return setting.Value != nil && *setting.Value == "1", nil
}

func (r *Repository) SetSettingValue(ctx context.Context, key, value string) error {
	var setting AppSetting
	err := r.db.WithContext(ctx).Where("key = ?", key).First(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.WithContext(ctx).Create(&AppSetting{Key: key, Value: &value}).Error
	}
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&AppSetting{}).Where("id = ?", setting.ID).Update("value", value).Error
}

// --- Public Holidays ---

func (r *Repository) ListPublicHolidays(ctx context.Context, year int, religion, search string, page, limit int) ([]PublicHoliday, int64, error) {
	applyFilters := func(q *gorm.DB) *gorm.DB {
		q = q.Where("EXTRACT(YEAR FROM holiday_date) = ?", year)
		rel := strings.TrimSpace(religion)
		if rel == "__none__" {
			q = q.Where("religion IS NULL OR religion = ''")
		} else if rel != "" {
			q = q.Where("LOWER(religion) = LOWER(?)", rel)
		}
		if s := strings.TrimSpace(strings.ToLower(search)); s != "" {
			like := "%" + s + "%"
			q = q.Where("LOWER(name) LIKE ? OR LOWER(COALESCE(description, '')) LIKE ? OR LOWER(COALESCE(religion, '')) LIKE ?", like, like, like)
		}
		return q
	}

	var total int64
	if err := applyFilters(r.db.WithContext(ctx).Model(&PublicHoliday{})).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []PublicHoliday
	err := applyFilters(r.db.WithContext(ctx).Model(&PublicHoliday{})).
		Order("holiday_date ASC, id ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) ListPublicHolidayYears(ctx context.Context) ([]int, error) {
	var years []int
	err := r.db.WithContext(ctx).Model(&PublicHoliday{}).
		Select("DISTINCT EXTRACT(YEAR FROM holiday_date)::int AS yr").
		Order("yr DESC").
		Pluck("yr", &years).Error
	return years, err
}

func (r *Repository) ListPublicHolidayReligions(ctx context.Context) ([]string, error) {
	var rels []string
	err := r.db.WithContext(ctx).Model(&PublicHoliday{}).
		Where("religion IS NOT NULL AND religion != ''").
		Distinct("religion").
		Pluck("religion", &rels).Error
	return rels, err
}
