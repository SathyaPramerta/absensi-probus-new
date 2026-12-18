package leave

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("leave request not found")

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *gorm.DB {
	return r.db
}

func (r *Repository) FindStaffByID(ctx context.Context, id uint) (*StaffUser, error) {
	var user StaffUser
	err := r.db.WithContext(ctx).
		Preload("Department").
		Preload("Position").
		First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetUsedLeaveDays(ctx context.Context, userID uint, year int) (int, error) {
	var total int64
	err := r.db.WithContext(ctx).
		Model(&LeaveRequest{}).
		Select("COALESCE(SUM(leave_days), 0)").
		Where("user_id = ? AND status = ? AND EXTRACT(YEAR FROM start_date) = ?", userID, StatusApproved, year).
		Scan(&total).Error
	return int(total), err
}

func (r *Repository) ListUserLeaveRequests(ctx context.Context, userID uint, page, limit int) ([]LeaveRequest, int64, error) {
	var rows []LeaveRequest
	var total int64

	q := r.db.WithContext(ctx).Model(&LeaveRequest{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("start_date ASC")
		}).
		Preload("Approver").
		Order("created_at DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) HasOverlappingActiveLeave(ctx context.Context, userID uint, startDate, endDate string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&LeaveRequest{}).
		Where("user_id = ? AND status IN ?", userID, []string{StatusPending, StatusApproved}).
		Where(
			"(start_date BETWEEN ? AND ?) OR (end_date BETWEEN ? AND ?) OR (start_date <= ? AND end_date >= ?)",
			startDate, endDate, startDate, endDate, startDate, endDate,
		).
		Count(&count).Error
	return count > 0, err
}

func (r *Repository) FindPhysicalAttendanceInRange(ctx context.Context, userID uint, startDate, endDate string) (*AttendanceRecord, error) {
	var row AttendanceRecord
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND attendance_date BETWEEN ? AND ? AND attendance_time IS NOT NULL", userID, startDate, endDate).
		Order("attendance_date ASC").
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, err
}

func (r *Repository) FindLeaveRequestByID(ctx context.Context, id uint) (*LeaveRequest, error) {
	var row LeaveRequest
	err := r.db.WithContext(ctx).
		Preload("User.Position").
		Preload("User.Department").
		Preload("Department").
		Preload("Approver").
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("start_date ASC")
		}).
		First(&row, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repository) ListTeamLeaveRequests(ctx context.Context, deptID, excludeUserID uint, statusFilter string, page, limit int) ([]LeaveRequest, int64, int64, error) {
	baseQ := r.db.WithContext(ctx).Model(&LeaveRequest{}).
		Where("department_id = ? AND user_id != ?", deptID, excludeUserID)

	var pendingCount int64
	if err := r.db.WithContext(ctx).Model(&LeaveRequest{}).
		Where("department_id = ? AND user_id != ? AND status = ?", deptID, excludeUserID, StatusPending).
		Count(&pendingCount).Error; err != nil {
		return nil, 0, 0, err
	}

	if statusFilter != "" && statusFilter != "all" {
		baseQ = baseQ.Where("status = ?", statusFilter)
	}

	var total int64
	if err := baseQ.Count(&total).Error; err != nil {
		return nil, 0, 0, err
	}

	offset := (page - 1) * limit
	var rows []LeaveRequest
	fetchQ := r.db.WithContext(ctx).
		Where("department_id = ? AND user_id != ?", deptID, excludeUserID)
	if statusFilter != "" && statusFilter != "all" {
		fetchQ = fetchQ.Where("status = ?", statusFilter)
	}

	err := fetchQ.
		Preload("User.Position").
		Preload("User.Department").
		Preload("Department").
		Preload("Approver").
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("start_date ASC")
		}).
		Order("created_at DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&rows).Error

	return rows, total, pendingCount, err
}

func (r *Repository) ListDepartmentUsers(ctx context.Context, deptID, excludeUserID uint) ([]StaffUser, error) {
	var users []StaffUser
	err := r.db.WithContext(ctx).
		Select("id, name, department_id, position_id").
		Where("department_id = ? AND id != ?", deptID, excludeUserID).
		Order("name ASC").
		Find(&users).Error
	return users, err
}

func (r *Repository) ListPublicHolidayYearsForUser(ctx context.Context, religion *string) ([]int, error) {
	q := r.db.WithContext(ctx).Model(&PublicHoliday{})
	if religion != nil && strings.TrimSpace(*religion) != "" {
		rel := strings.ToLower(strings.TrimSpace(*religion))
		q = q.Where("religion IS NULL OR religion = '' OR LOWER(religion) = ?", rel)
	}

	var years []int
	err := q.Select("DISTINCT EXTRACT(YEAR FROM holiday_date)::int AS yr").
		Order("yr DESC").
		Pluck("yr", &years).Error
	return years, err
}

func (r *Repository) ListPublicHolidaysForUserYear(ctx context.Context, religion *string, year int) ([]PublicHoliday, error) {
	q := r.db.WithContext(ctx).Model(&PublicHoliday{}).
		Where("EXTRACT(YEAR FROM holiday_date) = ?", year)

	if religion != nil && strings.TrimSpace(*religion) != "" {
		rel := strings.ToLower(strings.TrimSpace(*religion))
		q = q.Where("religion IS NULL OR religion = '' OR LOWER(religion) = ?", rel)
	}

	var rows []PublicHoliday
	err := q.Order("holiday_date ASC, id ASC").Find(&rows).Error
	return rows, err
}

func (r *Repository) FindPublicHolidayForUserOnDate(ctx context.Context, religion *string, dateStr string) (*PublicHoliday, error) {
	q := r.db.WithContext(ctx).Model(&PublicHoliday{}).Where("holiday_date = ?", dateStr)
	if religion != nil && strings.TrimSpace(*religion) != "" {
		rel := strings.ToLower(strings.TrimSpace(*religion))
		q = q.Where("religion IS NULL OR religion = '' OR LOWER(religion) = ?", rel)
	}

	var row PublicHoliday
	err := q.Order("CASE WHEN religion IS NOT NULL AND religion != '' THEN 0 ELSE 1 END, id ASC").
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repository) ListAttendanceOnDate(ctx context.Context, userID uint, dateStr string) ([]AttendanceRecord, error) {
	var rows []AttendanceRecord
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND attendance_date = ?", userID, dateStr).
		Order("attendance_time ASC").
		Find(&rows).Error
	return rows, err
}
