package sqlite

import (
	"context"
	"errors"
	"time"

	"github.com/nhassl3/rentsystem/internals/domain/models"
	"github.com/nhassl3/rentsystem/internals/storage"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Repository struct {
	*gorm.DB
}

func NewRepository(storagePath string, timeout time.Duration) *Repository {
	db, err := gorm.Open(sqlite.Open(storagePath), &gorm.Config{
		Logger:                logger.Default.LogMode(logger.Silent),
		DefaultContextTimeout: timeout,
	})
	if err != nil {
		panic("failed to connect database")
	}
	return &Repository{
		db,
	}
}

func (r *Repository) Get(ctx context.Context, carIdent any) (models.CarProp, error) {
	switch v := carIdent.(type) {
	case string:
		// Поиск по имени (brand + model) через связь с Car
		// Используем Joins для поиска по связанной таблице
		var carProp models.CarProp
		searchPattern := "%" + v + "%"
		err := r.DB.WithContext(ctx).
			Preload("Car", func(db *gorm.DB) *gorm.DB {
				return db.Preload("Engine").
					Preload("Transmission").
					Preload("Dimensions").
					Preload("Others")
			}).
			Joins("JOIN cars ON rent_cars.car = cars.id").
			Where("cars.brand || cars.model LIKE ?", searchPattern).
			First(&carProp).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return models.CarProp{}, storage.ErrCarNotFound
			}
			return models.CarProp{}, err
		}
		return carProp, nil
	case int64:
		// Поиск по ID может быть либо ID CarProp, либо ID Car
		// Сначала пробуем найти по ID CarProp
		var carProp models.CarProp
		err := r.DB.WithContext(ctx).
			Preload("Car", func(db *gorm.DB) *gorm.DB {
				return db.Preload("Engine").
					Preload("Transmission").
					Preload("Dimensions").
					Preload("Others")
			}).
			Where("id = ?", v).
			First(&carProp).Error

		if err == nil {
			return carProp, nil
		}
		// Если не найдено, ищем по CarID
		var carPropByCarID models.CarProp
		err = r.DB.WithContext(ctx).
			Preload("Car", func(db *gorm.DB) *gorm.DB {
				return db.Preload("Engine").
					Preload("Transmission").
					Preload("Dimensions").
					Preload("Others")
			}).
			Where("car = ?", v).
			First(&carPropByCarID).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return models.CarProp{}, storage.ErrCarNotFound
			}
			return models.CarProp{}, err
		}
		return carPropByCarID, nil
	case nil:
		return models.CarProp{}, storage.ErrInvalidIdentifier
	default:
		return models.CarProp{}, storage.ErrInvalidIdentifier
	}
}

func (r *Repository) List(ctx context.Context, offset, limit int64) ([]models.CarProp, error) {
	carProps := make([]models.CarProp, 0)

	err := r.DB.WithContext(ctx).
		Preload("Car", func(db *gorm.DB) *gorm.DB {
			return db.Preload("Engine").
				Preload("Transmission").
				Preload("Dimensions").
				Preload("Others")
		}).
		Offset(int(offset)).
		Limit(int(limit)).
		Find(&carProps).Error

	if err != nil {
		return nil, err
	}

	return carProps, nil
}
