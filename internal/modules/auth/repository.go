package auth

import (
	"context"
	"errors"

	"github.com/probus/absensi-probus-v2/pkg/database"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("record not found")

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindStaffByEmail(ctx context.Context, email string) (*StaffUser, error) {
	var user StaffUser
	err := r.db.WithContext(ctx).
		Preload("Department").
		Preload("Position").
		Where("LOWER(email) = LOWER(?)", email).
		First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &user, nil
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

func (r *Repository) UpdateStaffPIN(ctx context.Context, id uint, hashedPIN string) error {
	return r.db.WithContext(ctx).
		Model(&StaffUser{}).
		Where("id = ?", id).
		Update("pin", hashedPIN).Error
}

func (r *Repository) IsStaffActive(ctx context.Context, id uint) (bool, error) {
	var row struct {
		IsActive database.TinyBool `gorm:"column:is_active"`
	}
	err := r.db.WithContext(ctx).
		Model(&StaffUser{}).
		Select("is_active").
		Where("id = ?", id).
		Take(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return row.IsActive.Bool(), nil
}

func (r *Repository) FindAdminByEmail(ctx context.Context, email string) (*AdminUser, error) {
	var admin AdminUser
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?)", email).
		First(&admin).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &admin, nil
}

func (r *Repository) FindAdminByID(ctx context.Context, id uint) (*AdminUser, error) {
	var admin AdminUser
	err := r.db.WithContext(ctx).First(&admin, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &admin, nil
}

func (r *Repository) UpdateAdminPassword(ctx context.Context, id uint, hashedPassword string) error {
	return r.db.WithContext(ctx).
		Model(&AdminUser{}).
		Where("id = ?", id).
		Update("password", hashedPassword).Error
}
