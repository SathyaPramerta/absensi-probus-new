package adminmaster

import (
	"time"

	"github.com/probus/absensi-probus-v2/pkg/database"
)

var DefaultReligions = []string{"Islam", "Kristen", "Katolik", "Hindu", "Buddha", "Konghucu"}

type Department struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"column:name" json:"name"`
	UsersCount int64     `gorm:"-" json:"users_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Department) TableName() string { return "departments" }

type Position struct {
	ID         uint              `gorm:"primaryKey" json:"id"`
	Name       string            `gorm:"column:name" json:"name"`
	IsLeader   database.TinyBool `gorm:"column:is_leader" json:"is_leader"`
	UsersCount int64             `gorm:"-" json:"users_count"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (Position) TableName() string { return "positions" }

type WorkSchedule struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	Name      string            `gorm:"column:name" json:"name"`
	DaysCount int64             `gorm:"-" json:"days_count"`
	Days      []WorkScheduleDay `gorm:"foreignKey:WorkScheduleID" json:"days,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (WorkSchedule) TableName() string { return "work_schedules" }

type WorkScheduleDay struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	WorkScheduleID uint              `gorm:"column:work_schedule_id" json:"work_schedule_id"`
	DayOfWeek      int16             `gorm:"column:day_of_week" json:"day_of_week"`
	CheckInTime    string            `gorm:"column:check_in_time" json:"check_in_time"`
	CheckOutTime   string            `gorm:"column:check_out_time" json:"check_out_time"`
	IsWorkday      database.TinyBool `gorm:"column:is_workday" json:"is_workday"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

func (WorkScheduleDay) TableName() string { return "work_schedule_days" }

type StaffUser struct {
	ID                     uint              `gorm:"primaryKey" json:"id"`
	DepartmentID           uint              `gorm:"column:department_id" json:"department_id"`
	PositionID             uint              `gorm:"column:position_id" json:"position_id"`
	WorkScheduleID         *uint             `gorm:"column:work_schedule_id" json:"work_schedule_id"`
	Name                   string            `gorm:"column:name" json:"name"`
	Email                  string            `gorm:"column:email" json:"email"`
	Religion               *string           `gorm:"column:religion" json:"religion"`
	PIN                    string            `gorm:"column:pin" json:"-"`
	IsActive               database.TinyBool `gorm:"column:is_active" json:"is_active"`
	JoinDate               *time.Time        `gorm:"column:join_date;type:date" json:"join_date"`
	OfficialDate           *time.Time        `gorm:"column:official_date;type:date" json:"official_date"`
	LeaveQuotaOverride     *int16            `gorm:"column:leave_quota_override" json:"leave_quota_override"`
	LeaveQuotaOverrideYear *int16            `gorm:"column:leave_quota_override_year" json:"leave_quota_override_year"`
	Department             *Department       `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Position               *Position         `gorm:"foreignKey:PositionID" json:"position,omitempty"`
	WorkSchedule           *WorkSchedule     `gorm:"foreignKey:WorkScheduleID" json:"work_schedule,omitempty"`
	CreatedAt              time.Time         `json:"created_at"`
	UpdatedAt              time.Time         `json:"updated_at"`
}

func (StaffUser) TableName() string { return "users" }

type OfficeReminder struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	Title     string            `gorm:"column:title" json:"title"`
	Content   string            `gorm:"column:content" json:"content"`
	IsActive  database.TinyBool `gorm:"column:is_active" json:"is_active"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (OfficeReminder) TableName() string { return "office_reminders" }

type OfficeLocation struct {
	ID                uint              `gorm:"primaryKey" json:"id"`
	Name              string            `gorm:"column:name" json:"name"`
	Latitude          float64           `gorm:"column:latitude" json:"latitude"`
	Longitude         float64           `gorm:"column:longitude" json:"longitude"`
	RadiusMeters      int               `gorm:"column:radius_meters" json:"radius_meters"`
	MaxAccuracyMeters *int              `gorm:"column:max_accuracy_meters" json:"max_accuracy_meters"`
	IsActive          database.TinyBool `gorm:"column:is_active" json:"is_active"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

func (OfficeLocation) TableName() string { return "office_locations" }

type AppSetting struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Key       string    `gorm:"column:key" json:"key"`
	Value     *string   `gorm:"column:value" json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (AppSetting) TableName() string { return "app_settings" }

type PublicHoliday struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"column:name" json:"name"`
	HolidayDate time.Time `gorm:"column:holiday_date;type:date" json:"holiday_date"`
	Description *string   `gorm:"column:description" json:"description"`
	Religion    *string   `gorm:"column:religion" json:"religion"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (PublicHoliday) TableName() string { return "public_holidays" }

type AttendanceRow struct {
	ID             uint      `gorm:"primaryKey"`
	UserID         uint      `gorm:"column:user_id"`
	AttendanceDate time.Time `gorm:"column:attendance_date;type:date"`
}

func (AttendanceRow) TableName() string { return "attendance" }
