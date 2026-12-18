package adminops

import (
	"time"

	"github.com/probus/absensi-probus-v2/pkg/database"
)

type AdminUser struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"column:name"`
	Email string `gorm:"column:email"`
}

func (AdminUser) TableName() string { return "admins" }

type Department struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"column:name" json:"name"`
}

func (Department) TableName() string { return "departments" }

type Position struct {
	ID       uint              `gorm:"primaryKey" json:"id"`
	Name     string            `gorm:"column:name" json:"name"`
	IsLeader database.TinyBool `gorm:"column:is_leader" json:"is_leader"`
}

func (Position) TableName() string { return "positions" }

type WorkScheduleDay struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	WorkScheduleID uint              `gorm:"column:work_schedule_id" json:"work_schedule_id"`
	DayOfWeek      int16             `gorm:"column:day_of_week" json:"day_of_week"`
	CheckInTime    string            `gorm:"column:check_in_time" json:"check_in_time"`
	CheckOutTime   string            `gorm:"column:check_out_time" json:"check_out_time"`
	IsWorkday      database.TinyBool `gorm:"column:is_workday" json:"is_workday"`
}

func (WorkScheduleDay) TableName() string { return "work_schedule_days" }

type WorkSchedule struct {
	ID   uint              `gorm:"primaryKey" json:"id"`
	Name string            `gorm:"column:name" json:"name"`
	Days []WorkScheduleDay `gorm:"foreignKey:WorkScheduleID" json:"days,omitempty"`
}

func (WorkSchedule) TableName() string { return "work_schedules" }

type StaffUser struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	DepartmentID   uint              `gorm:"column:department_id" json:"department_id"`
	PositionID     uint              `gorm:"column:position_id" json:"position_id"`
	WorkScheduleID *uint             `gorm:"column:work_schedule_id" json:"work_schedule_id"`
	Name           string            `gorm:"column:name" json:"name"`
	Email          string            `gorm:"column:email" json:"email"`
	Religion       *string           `gorm:"column:religion" json:"religion"`
	IsActive       database.TinyBool `gorm:"column:is_active" json:"is_active"`
	Department     *Department       `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Position       *Position         `gorm:"foreignKey:PositionID" json:"position,omitempty"`
	WorkSchedule   *WorkSchedule     `gorm:"foreignKey:WorkScheduleID" json:"work_schedule,omitempty"`
}

func (StaffUser) TableName() string { return "users" }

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
	User             *StaffUser `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Attendance) TableName() string { return "attendance" }

type LeaveRequestItem struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	LeaveRequestID uint      `gorm:"column:leave_request_id" json:"leave_request_id"`
	StartDate      time.Time `gorm:"column:start_date;type:date" json:"start_date"`
	EndDate        time.Time `gorm:"column:end_date;type:date" json:"end_date"`
	Category       string    `gorm:"column:category" json:"category"`
	DaysCount      int16     `gorm:"column:days_count" json:"days_count"`
	Note           *string   `gorm:"column:note" json:"note"`
}

func (LeaveRequestItem) TableName() string { return "leave_request_items" }

type LeaveRequest struct {
	ID                     uint               `gorm:"primaryKey" json:"id"`
	UserID                 uint               `gorm:"column:user_id" json:"user_id"`
	DepartmentID           uint               `gorm:"column:department_id" json:"department_id"`
	StartDate              time.Time          `gorm:"column:start_date;type:date" json:"start_date"`
	EndDate                time.Time          `gorm:"column:end_date;type:date" json:"end_date"`
	TotalDays              int16              `gorm:"column:total_days" json:"total_days"`
	LeaveDays              int16              `gorm:"column:leave_days" json:"leave_days"`
	TukarOffDays           int16              `gorm:"column:tukar_off_days" json:"tukar_off_days"`
	PublicHolidayDays      int16              `gorm:"column:public_holiday_days" json:"public_holiday_days"`
	LeaveDutyDays          int16              `gorm:"column:leave_duty_days" json:"leave_duty_days"`
	SpecialLeaveDays       int16              `gorm:"column:special_leave_days" json:"special_leave_days"`
	EarlyLeaveDays         int16              `gorm:"column:early_leave_days" json:"early_leave_days"`
	LateArrivalDays        int16              `gorm:"column:late_arrival_days" json:"late_arrival_days"`
	SickDays               int16              `gorm:"column:sick_days" json:"sick_days"`
	PaidDays               int16              `gorm:"column:paid_days" json:"paid_days"`
	UnpaidDays             int16              `gorm:"column:unpaid_days" json:"unpaid_days"`
	Reason                 string             `gorm:"column:reason" json:"reason"`
	MedicalCertificatePath *string            `gorm:"column:medical_certificate_path" json:"medical_certificate_path"`
	Status                 string             `gorm:"column:status" json:"status"`
	ApprovedBy             *uint              `gorm:"column:approved_by" json:"approved_by"`
	ActionAt               *time.Time         `gorm:"column:action_at" json:"action_at"`
	ActionNote             *string            `gorm:"column:action_note" json:"action_note"`
	CreatedAt              time.Time          `json:"created_at"`
	UpdatedAt              time.Time          `json:"updated_at"`
	User                   *StaffUser         `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Department             *Department        `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Approver               *StaffUser         `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
	Items                  []LeaveRequestItem `gorm:"foreignKey:LeaveRequestID" json:"items,omitempty"`
}

func (LeaveRequest) TableName() string { return "leave_requests" }

type PublicHoliday struct {
	ID          uint      `gorm:"primaryKey"`
	Name        string    `gorm:"column:name"`
	HolidayDate time.Time `gorm:"column:holiday_date;type:date"`
	Religion    *string   `gorm:"column:religion"`
}

func (PublicHoliday) TableName() string { return "public_holidays" }
