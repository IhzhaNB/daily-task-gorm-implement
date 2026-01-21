package repository

import (
	"context"
	"session-28/internal/data/entity"
	"session-28/internal/dto"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TourRepository interface {
	FindAll(ctx context.Context, f dto.TourFilterRequest) ([]entity.Tour, int64, error)
	FindByID(ctx context.Context, id uint) (*entity.Tour, error)
}

type tourRepository struct {
	db *gorm.DB
}

func NewTourRepository(db *gorm.DB) TourRepository {
	return &tourRepository{db}
}

// FindAll with Search & Sorting
func (r *tourRepository) FindAll(ctx context.Context, f dto.TourFilterRequest) ([]entity.Tour, int64, error) {
	var tours []entity.Tour
	var totalItems int64

	query := r.db.Model(&entity.Tour{}).
		Preload("Location").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_main = ?", true).Limit(1)
		}).
		Preload("Reviews").
		Preload("Schedules", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ? AND start_date >= ?", "open", time.Now()).
				Order("start_date ASC")
		}).
		Joins("LEFT JOIN locations ON locations.id = tours.location_id")

	// Filter Search
	if f.Search != "" {
		searchPattern := "%" + strings.ToLower(f.Search) + "%"
		query = query.Where("LOWER(tours.name) LIKE ? OR "+
			"LOWER(locations.city) LIKE ? OR "+
			"LOWER(locations.country) LIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	// Date Filter
	if f.Date != "" {
		if parsedDate, err := time.Parse("2006-01-02", f.Date); err == nil {
			query = query.Joins("JOIN tour_schedules ts ON ts.tour_id = tours.id").
				Where("ts.start_date >= ? AND ts.status = ?", parsedDate, "open").
				Group("tours.id")
		}
	}

	// Count Total
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// Sorting
	switch f.SortBy {
	case "price_low":
		query = query.Order("tours.base_price ASC")
	case "price_high":
		query = query.Order("tours.base_price DESC")
	case "name_asc":
		query = query.Order("tours.name ASC")
	case "name_desc":
		query = query.Order("tours.name DESC")
	case "date_asc":
		query = query.Joins("LEFT JOIN tour_schedules ts2 ON ts2.tour_id = tours.id AND ts2.status = ?", "open").
			Order("ts2.start_date ASC")
	case "date_desc":
		query = query.Joins("LEFT JOIN tour_schedules ts2 ON ts2.tour_id = tours.id AND ts2.status = ?", "open").
			Order("ts2.start_date DESC")
	default:
		query = query.Order("tours.created_at DESC")
	}

	// Pagination
	offset := (f.Page - 1) * f.Limit
	err := query.Limit(f.Limit).Offset(offset).Find(&tours).Error

	return tours, totalItems, err
}

// Find Detail Information Tour
func (r *tourRepository) FindByID(ctx context.Context, id uint) (*entity.Tour, error) {
	var tour entity.Tour

	err := r.db.Preload("Location").
		Preload("Images").
		Preload("Categories").
		Preload("Itineraries", func(db *gorm.DB) *gorm.DB {
			return db.Order("day_number ASC")
		}).
		Preload("Schedules", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "open").Order("start_date ASC")
		}).
		Preload("Reviews", func(db *gorm.DB) *gorm.DB {
			return db.Preload("User").Order("created_at DESC")
		}).
		First(&tour, id).Error

	if err != nil {
		return nil, err
	}

	return &tour, nil
}
