package leave

import (
	"time"

	"github.com/probus/absensi-probus-v2/pkg/database"
)

const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusCancelled = "cancelled"

	CategoryCuti              = "Cuti"
	CategoryTukarPH           = "Tukar PH"
	CategoryPublicHoliday     = "Public Holiday"
	CategoryIzinTinggalTugas  = "Izin Meninggalkan Tugas"
	CategoryCutiKhusus        = "Cuti Khusus"
	CategoryIzinPulangCepat   = "Izin Pulang Cepat"
	CategoryIzinDatangTelat   = "Izin Datang Terlambat"
	CategorySakit             = "Sakit"
)

var ValidCategories = []string{
	CategoryCuti,
	CategoryTukarPH,
	CategoryPublicHoliday,
	CategoryIzinTinggalTugas,
	CategoryCutiKhusus,
	CategoryIzinPulangCepat,
	CategoryIzinDatangTelat,
	CategorySakit,
}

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

type StaffUser struct {
	ID                     uint              `gorm:"primaryKey" json:"id"`
	DepartmentID           uint              `gorm:"column:department_id" json:"department_id"`
	PositionID             uint              `gorm:"column:position_id" json:"position_id"`
	Name                   string            `gorm:"column:name" json:"name"`
	Email                  string            `gorm:"column:email" json:"email"`
	Religion               *string           `gorm:"column:religion" json:"religion"`
	IsActive               database.TinyBool `gorm:"column:is_active" json:"is_active"`
	JoinDate               *time.Time        `gorm:"column:join_date;type:date" json:"join_date"`
	OfficialDate           *time.Time        `gorm:"column:official_date;type:date" json:"official_date"`
	LeaveQuotaOverride     *int16            `gorm:"column:leave_quota_override" json:"leave_quota_override"`
	LeaveQuotaOverrideYear *int16            `gorm:"column:leave_quota_override_year" json:"leave_quota_override_year"`
	Department             *Department       `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Position               *Position         `gorm:"foreignKey:PositionID" json:"position,omitempty"`
}

func (StaffUser) TableName() string { return "users" }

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

type LeaveRequestItem struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	LeaveRequestID uint      `gorm:"column:leave_request_id" json:"leave_request_id"`
	StartDate      time.Time `gorm:"column:start_date;type:date" json:"start_date"`
	EndDate        time.Time `gorm:"column:end_date;type:date" json:"end_date"`
	Category       string    `gorm:"column:category" json:"category"`
	DaysCount      int16     `gorm:"column:days_count" json:"days_count"`
	Note           *string   `gorm:"column:note" json:"note"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (LeaveRequestItem) TableName() string { return "leave_request_items" }

type PublicHoliday struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"column:name" json:"name"`
	HolidayDate time.Time `gorm:"column:holiday_date;type:date" json:"holiday_date"`
	Description *string   `gorm:"column:description" json:"description"`
	Religion    *string   `gorm:"column:religion" json:"religion"`
}

func (PublicHoliday) TableName() string { return "public_holidays" }

type AttendanceRecord struct {
	ID             uint       `gorm:"primaryKey"`
	UserID         uint       `gorm:"column:user_id"`
	AttendanceDate time.Time  `gorm:"column:attendance_date;type:date"`
	AttendanceTime *time.Time `gorm:"column:attendance_time"`
	IPAddress      *string    `gorm:"column:ip_address"`
	LocationName   *string    `gorm:"column:location_name"`
	Latitude       *float64   `gorm:"column:latitude"`
	Longitude      *float64   `gorm:"column:longitude"`
	DistanceMeters *float64   `gorm:"column:distance_meters"`
	Device         *string    `gorm:"column:device"`
	Note           *string    `gorm:"column:note"`
	Signature      *string    `gorm:"column:signature"`
	SignedAt       *time.Time `gorm:"column:signed_at"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (AttendanceRecord) TableName() string { return "attendance" }
