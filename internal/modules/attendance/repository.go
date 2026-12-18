package attendance

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindStaffByID(ctx context.Context, id uint) (*StaffUser, error) {
	var user StaffUser
	err := r.db.WithContext(ctx).
		Preload("Department").
		Preload("Position").
		First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) DeleteTemporaryAbsenceNotesToday(ctx context.Context, userID uint, today string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND attendance_date = ? AND attendance_time IS NULL", userID, today).
		Where("note LIKE ? OR note LIKE ?", "%Pulang Cepat%", "%Datang Terlambat%").
		Delete(&Attendance{}).Error
}

func (r *Repository) ListTodayAttendances(ctx context.Context, userID uint, today string) ([]Attendance, error) {
	var rows []Attendance
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND attendance_date = ?", userID, today).
		Order("attendance_time ASC").
		Find(&rows).Error
	return rows, err
}

func (r *Repository) FindLatestActualToday(ctx context.Context, userID uint, today string) (*Attendance, error) {
	var row Attendance
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND attendance_date = ? AND attendance_time IS NOT NULL", userID, today).
		Order("attendance_time DESC").
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repository) HasBlockingAbsenceToday(ctx context.Context, userID uint, today string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&Attendance{}).
		Where("user_id = ? AND attendance_date = ? AND attendance_time IS NULL", userID, today).
		Where("note IS NULL OR (note NOT LIKE ? AND note NOT LIKE ?)", "%Pulang Cepat%", "%Datang Terlambat%").
		Count(&count).Error
	return count > 0, err
}

func (r *Repository) HasCheckedInToday(ctx context.Context, userID uint, today string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&Attendance{}).
		Where("user_id = ? AND attendance_date = ? AND attendance_time IS NOT NULL", userID, today).
		Count(&count).Error
	return count > 0, err
}

func (r *Repository) CreateAttendance(ctx context.Context, att *Attendance) error {
	return r.db.WithContext(ctx).Create(att).Error
}

func (r *Repository) FindTop3CheckInsToday(ctx context.Context, today string) ([]struct {
	UserID  uint `gorm:"column:user_id"`
	FirstID uint `gorm:"column:first_id"`
}, error) {
	var rows []struct {
		UserID  uint `gorm:"column:user_id"`
		FirstID uint `gorm:"column:first_id"`
	}
	err := r.db.WithContext(ctx).
		Model(&Attendance{}).
		Select("user_id, MIN(id) AS first_id").
		Where("attendance_date = ? AND attendance_time IS NOT NULL", today).
		Group("user_id").
		Order("MIN(attendance_time) ASC, MIN(id) ASC").
		Limit(3).
		Scan(&rows).Error
	return rows, err
}

func (r *Repository) FindWorkScheduleDay(ctx context.Context, scheduleID uint, dayOfWeek int) (*WorkScheduleDay, error) {
	var day WorkScheduleDay
	err := r.db.WithContext(ctx).
		Where("work_schedule_id = ? AND day_of_week = ?", scheduleID, dayOfWeek).
		First(&day).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &day, nil
}

func (r *Repository) ListActiveOfficeLocations(ctx context.Context) ([]OfficeLocation, error) {
	var locations []OfficeLocation
	err := r.db.WithContext(ctx).
		Where("is_active = ?", 1).
		Order("id ASC").
		Find(&locations).Error
	return locations, err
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

func (r *Repository) FindLatestActiveReminder(ctx context.Context) (*OfficeReminder, error) {
	var reminder OfficeReminder
	err := r.db.WithContext(ctx).
		Where("is_active = ?", 1).
		Order("created_at DESC").
		First(&reminder).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &reminder, nil
}

func (r *Repository) ListActiveUsers(ctx context.Context) ([]StaffUser, error) {
	var users []StaffUser
	err := r.db.WithContext(ctx).
		Where("is_active = ?", 1).
		Preload("Department").
		Preload("Position").
		Order("name ASC").
		Find(&users).Error
	return users, err
}

func (r *Repository) ListApprovedLeaveItemsToday(ctx context.Context, today string) ([]LeaveRequestItem, error) {
	var items []LeaveRequestItem
	err := r.db.WithContext(ctx).
		Joins("JOIN leave_requests ON leave_requests.id = leave_request_items.leave_request_id").
		Where("leave_request_items.start_date <= ? AND leave_request_items.end_date >= ?", today, today).
		Where("leave_requests.status = ?", "approved").
		Preload("LeaveRequest").
		Order("leave_request_items.id ASC").
		Find(&items).Error
	return items, err
}

func (r *Repository) FindApprovedLeaveItemForUserToday(ctx context.Context, userID uint, category, today string) (*LeaveRequestItem, error) {
	var item LeaveRequestItem
	err := r.db.WithContext(ctx).
		Joins("JOIN leave_requests ON leave_requests.id = leave_request_items.leave_request_id").
		Where("leave_request_items.category = ? AND leave_request_items.start_date <= ? AND leave_request_items.end_date >= ?", category, today, today).
		Where("leave_requests.user_id = ? AND leave_requests.status = ?", userID, "approved").
		Preload("LeaveRequest").
		First(&item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}
