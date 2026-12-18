package adminops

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

func (r *Repository) FindAdminByID(ctx context.Context, id uint) (*AdminUser, error) {
	var admin AdminUser
	if err := r.db.WithContext(ctx).First(&admin, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &admin, nil
}

func (r *Repository) ListActiveUsersForDashboard(ctx context.Context) ([]StaffUser, error) {
	var users []StaffUser
	err := r.db.WithContext(ctx).
		Where("is_active = ?", 1).
		Preload("Department").
		Preload("Position").
		Preload("WorkSchedule.Days").
		Order("name ASC").
		Find(&users).Error
	return users, err
}

func (r *Repository) ListAttendancesBetween(ctx context.Context, minDate, maxDate string) ([]Attendance, error) {
	var rows []Attendance
	err := r.db.WithContext(ctx).
		Where("attendance_date BETWEEN ? AND ?", minDate, maxDate).
		Order("attendance_time ASC").
		Find(&rows).Error
	return rows, err
}

func (r *Repository) ListActiveUsersFiltered(ctx context.Context, userID, departmentID, positionID uint) ([]StaffUser, error) {
	q := r.db.WithContext(ctx).Model(&StaffUser{}).Where("is_active = ?", 1)
	if userID > 0 {
		q = q.Where("id = ?", userID)
	}
	if departmentID > 0 {
		q = q.Where("department_id = ?", departmentID)
	}
	if positionID > 0 {
		q = q.Where("position_id = ?", positionID)
	}
	var users []StaffUser
	err := q.Preload("Department").
		Preload("Position").
		Preload("WorkSchedule.Days").
		Order("name ASC").
		Find(&users).Error
	return users, err
}

func (r *Repository) ListAttendancesFiltered(ctx context.Context, startDate, endDate string, userID, departmentID, positionID uint) ([]Attendance, error) {
	q := r.db.WithContext(ctx).Model(&Attendance{})
	if startDate != "" {
		q = q.Where("attendance_date >= ?", startDate)
	}
	if endDate != "" {
		q = q.Where("attendance_date <= ?", endDate)
	}
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	}
	if departmentID > 0 {
		q = q.Where("user_id IN (SELECT id FROM users WHERE department_id = ?)", departmentID)
	}
	if positionID > 0 {
		q = q.Where("user_id IN (SELECT id FROM users WHERE position_id = ?)", positionID)
	}
	var rows []Attendance
	err := q.Order("attendance_date ASC, attendance_time ASC").Find(&rows).Error
	return rows, err
}

func (r *Repository) ListDepartments(ctx context.Context) ([]Department, error) {
	var rows []Department
	err := r.db.WithContext(ctx).Order("name ASC").Find(&rows).Error
	return rows, err
}

func (r *Repository) ListPositions(ctx context.Context) ([]Position, error) {
	var rows []Position
	err := r.db.WithContext(ctx).Order("name ASC").Find(&rows).Error
	return rows, err
}

func (r *Repository) FindAttendanceByID(ctx context.Context, id uint) (*Attendance, error) {
	var att Attendance
	if err := r.db.WithContext(ctx).Preload("User").First(&att, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &att, nil
}

func (r *Repository) ListUserAttendanceOnDate(ctx context.Context, userID uint, dateStr string) ([]Attendance, error) {
	var rows []Attendance
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND attendance_date = ?", userID, dateStr).
		Order("attendance_time ASC").
		Find(&rows).Error
	return rows, err
}

func (r *Repository) AttendanceExistsOnDate(ctx context.Context, userID uint, dateStr string) (bool, error) {
	var cnt int64
	err := r.db.WithContext(ctx).Model(&Attendance{}).
		Where("user_id = ? AND attendance_date = ?", userID, dateStr).
		Count(&cnt).Error
	return cnt > 0, err
}

func (r *Repository) StaffExists(ctx context.Context, userID uint) (bool, error) {
	var cnt int64
	err := r.db.WithContext(ctx).Model(&StaffUser{}).Where("id = ?", userID).Count(&cnt).Error
	return cnt > 0, err
}

func (r *Repository) FindStaffWithRelations(ctx context.Context, userID uint) (*StaffUser, error) {
	var u StaffUser
	err := r.db.WithContext(ctx).
		Preload("Department").
		Preload("Position").
		First(&u, userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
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

func (r *Repository) ListAdminLeaves(ctx context.Context, deptID uint, status string, year, month int, search string, filterProrata bool, page, limit int) ([]LeaveRequest, int64, map[string]int64, error) {
	applyFilters := func(q *gorm.DB) *gorm.DB {
		if deptID > 0 {
			q = q.Where("department_id = ?", deptID)
		}
		if status != "" {
			q = q.Where("status = ?", status)
		}
		if year > 0 {
			q = q.Where("EXTRACT(YEAR FROM start_date) = ?", year)
		}
		if month > 0 {
			q = q.Where("EXTRACT(MONTH FROM start_date) = ?", month)
		}
		if s := strings.TrimSpace(strings.ToLower(search)); s != "" {
			like := "%" + s + "%"
			q = q.Where("user_id IN (SELECT id FROM users WHERE LOWER(name) LIKE ? OR LOWER(email) LIKE ?)", like, like)
		}
		if filterProrata {
			q = q.Where("leave_duty_days > 0")
		}
		return q
	}

	var total int64
	if err := applyFilters(r.db.WithContext(ctx).Model(&LeaveRequest{})).Count(&total).Error; err != nil {
		return nil, 0, nil, err
	}

	var rows []LeaveRequest
	err := applyFilters(r.db.WithContext(ctx).Model(&LeaveRequest{})).
		Preload("User.Department").
		Preload("User.Position").
		Preload("Department").
		Preload("Approver").
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("start_date ASC")
		}).
		Order("created_at DESC, id DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, 0, nil, err
	}

	stats := map[string]int64{"total": 0, "approved": 0, "pending": 0, "prorata_duty": 0}
	if year > 0 {
		var cTotal, cApp, cPend, cPro int64
		_ = r.db.WithContext(ctx).Model(&LeaveRequest{}).Where("EXTRACT(YEAR FROM start_date) = ?", year).Count(&cTotal).Error
		_ = r.db.WithContext(ctx).Model(&LeaveRequest{}).Where("EXTRACT(YEAR FROM start_date) = ? AND status = ?", year, "approved").Count(&cApp).Error
		_ = r.db.WithContext(ctx).Model(&LeaveRequest{}).Where("EXTRACT(YEAR FROM start_date) = ? AND status = ?", year, "pending").Count(&cPend).Error
		_ = r.db.WithContext(ctx).Model(&LeaveRequest{}).Where("EXTRACT(YEAR FROM start_date) = ? AND leave_duty_days > 0", year).Count(&cPro).Error
		stats["total"] = cTotal
		stats["approved"] = cApp
		stats["pending"] = cPend
		stats["prorata_duty"] = cPro
	}

	return rows, total, stats, nil
}
