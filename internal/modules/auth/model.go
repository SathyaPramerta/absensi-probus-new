package auth

import (
	"time"

	"github.com/probus/absensi-probus-v2/pkg/database"
)

type Department struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `json:"name"`
}

func (Department) TableName() string {
	return "departments"
}

type Position struct {
	ID       uint              `gorm:"primaryKey" json:"id"`
	Name     string            `json:"name"`
	IsLeader database.TinyBool `gorm:"column:is_leader" json:"is_leader"`
}

func (Position) TableName() string {
	return "positions"
}

// StaffUser maps to the existing `users` table in PostgreSQL `absensi_dev`.
type StaffUser struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	DepartmentID   uint              `json:"department_id"`
	PositionID     uint              `json:"position_id"`
	WorkScheduleID *uint             `json:"work_schedule_id"`
	Name           string            `json:"name"`
	Email          string            `json:"email"`
	PIN            string            `gorm:"column:pin" json:"-"`
	IsActive       database.TinyBool `gorm:"column:is_active" json:"is_active"`
	Department     *Department       `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Position       *Position         `gorm:"foreignKey:PositionID" json:"position,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

func (StaffUser) TableName() string {
	return "users"
}

// AdminUser maps to the existing `admins` table in PostgreSQL `absensi_dev`.
type AdminUser struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `gorm:"column:password" json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (AdminUser) TableName() string {
	return "admins"
}
