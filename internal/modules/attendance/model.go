package attendance

import (
	"time"

	"github.com/probus/absensi-probus-v2/pkg/database"
)

type Attendance struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	UserID           uint       `gorm:"column:user_id" json:"user_id"`
	AttendanceDate   time.Time  `gorm:"column:attendance_date;type:date" json:"attendance_date"`
	AttendanceTime   *time.Time `gorm:"column:attendance_time" json:"attendance_time"`
	IPAddress        *string    `gorm:"column:ip_address" json:"ip_address"`
	LocationName     *string    `gorm:"column:location_name" json:"location_name"`
	Latitude         *float64   `gorm:"column:latitude" json:"latitude"`
	Longitude        *float64   `gorm:"column:longitude" json:"longitude"`
	LocationAccuracy *float64   `gorm:"column:location_accuracy" json:"location_accuracy"`
	DistanceMeters   *float64   `gorm:"column:distance_meters" json:"distance_meters"`
	Device           *string    `gorm:"column:device" json:"device"`
	Note             *string    `gorm:"column:note" json:"note"`
	Signature        *string    `gorm:"column:signature" json:"signature"`
	SignedAt         *time.Time `gorm:"column:signed_at" json:"signed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (Attendance) TableName() string {
	return "attendance"
}

type OfficeLocation struct {
	ID                uint              `gorm:"primaryKey" json:"id"`
	Name              string            `gorm:"column:name" json:"name"`
	Latitude          float64           `gorm:"column:latitude" json:"latitude"`
	Longitude         float64           `gorm:"column:longitude" json:"longitude"`
	RadiusMeters      int               `gorm:"column:radius_meters" json:"radius_meters"`
	MaxAccuracyMeters *int              `gorm:"column:max_accuracy_meters" json:"max_accuracy_meters"`
	IsActive          database.TinyBool `gorm:"column:is_active" json:"is_active"`
}

func (OfficeLocation) TableName() string {
	return "office_locations"
}

type AppSetting struct {
	ID    uint    `gorm:"primaryKey" json:"id"`
	Key   string  `gorm:"column:key" json:"key"`
	Value *string `gorm:"column:value" json:"value"`
}

func (AppSetting) TableName() string {
	return "app_settings"
}

type WorkScheduleDay struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	WorkScheduleID uint              `gorm:"column:work_schedule_id" json:"work_schedule_id"`
	DayOfWeek      int               `gorm:"column:day_of_week" json:"day_of_week"`
	CheckInTime    string            `gorm:"column:check_in_time" json:"check_in_time"`
	CheckOutTime   string            `gorm:"column:check_out_time" json:"check_out_time"`
	IsWorkday      database.TinyBool `gorm:"column:is_workday" json:"is_workday"`
}

func (WorkScheduleDay) TableName() string {
	return "work_schedule_days"
}

type OfficeReminder struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	Title     string            `gorm:"column:title" json:"title"`
	Content   string            `gorm:"column:content" json:"content"`
	IsActive  database.TinyBool `gorm:"column:is_active" json:"is_active"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (OfficeReminder) TableName() string {
	return "office_reminders"
}

type Department struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"column:name"`
}

func (Department) TableName() string { return "departments" }

type Position struct {
	ID       uint              `gorm:"primaryKey"`
	Name     string            `gorm:"column:name"`
	IsLeader database.TinyBool `gorm:"column:is_leader"`
}

func (Position) TableName() string { return "positions" }

type StaffUser struct {
	ID             uint              `gorm:"primaryKey"`
	DepartmentID   uint              `gorm:"column:department_id"`
	PositionID     uint              `gorm:"column:position_id"`
	WorkScheduleID *uint             `gorm:"column:work_schedule_id"`
	Name           string            `gorm:"column:name"`
	IsActive       database.TinyBool `gorm:"column:is_active"`
	Department     *Department       `gorm:"foreignKey:DepartmentID"`
	Position       *Position         `gorm:"foreignKey:PositionID"`
}

func (StaffUser) TableName() string { return "users" }

type LeaveRequest struct {
	ID     uint   `gorm:"primaryKey"`
	UserID uint   `gorm:"column:user_id"`
	Reason string `gorm:"column:reason"`
	Status string `gorm:"column:status"`
}

func (LeaveRequest) TableName() string { return "leave_requests" }

type LeaveRequestItem struct {
	ID             uint          `gorm:"primaryKey"`
	LeaveRequestID uint          `gorm:"column:leave_request_id"`
	StartDate      time.Time     `gorm:"column:start_date;type:date"`
	EndDate        time.Time     `gorm:"column:end_date;type:date"`
	Category       string        `gorm:"column:category"`
	Note           *string       `gorm:"column:note"`
	LeaveRequest   *LeaveRequest `gorm:"foreignKey:LeaveRequestID"`
}

func (LeaveRequestItem) TableName() string { return "leave_request_items" }
