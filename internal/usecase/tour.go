package usecase

import (
	"context"
	"math"
	"session-28/internal/data/entity"
	"session-28/internal/data/repository"
	"session-28/internal/dto"
	"time"
)

type TourService interface {
	GetListTours(ctx context.Context, req dto.TourFilterRequest) ([]dto.TourCardResponse, dto.Pagination, error)
	GetTourDetail(ctx context.Context, id uint) (*dto.TourDetailResponse, error)
}

type tourService struct {
	repo repository.Repository
}

func NewTourService(repo repository.Repository) TourService {
	return &tourService{repo}
}

func (s *tourService) GetListTours(ctx context.Context, req dto.TourFilterRequest) ([]dto.TourCardResponse, dto.Pagination, error) {
	// Set default limit jika kosong
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Limit == 0 {
		req.Limit = 5
	}

	// 1. Panggil Repository
	tours, total, err := s.repo.TourRepo.FindAll(ctx, req)
	if err != nil {
		return nil, dto.Pagination{}, err
	}

	var tourResponses []dto.TourCardResponse
	for _, t := range tours {
		tourResponses = append(tourResponses, s.toCardResponse(t))
	}

	// Pagination
	totalPages := int(math.Ceil(float64(total) / float64(req.Limit)))
	pagination := dto.Pagination{
		CurrentPage:  req.Page,
		Limit:        req.Limit,
		TotalPages:   totalPages,
		TotalRecords: total,
	}

	return tourResponses, pagination, nil
}

func (s *tourService) GetTourDetail(ctx context.Context, id uint) (*dto.TourDetailResponse, error) {
	tour, err := s.repo.TourRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toDetailResponse(tour), nil
}

func (s *tourService) toCardResponse(tour entity.Tour) dto.TourCardResponse {
	// Rating
	rating, reviewCount := s.calculateRating(tour.Reviews)

	// Image
	imageURL := s.getMainImage(tour.Images)

	// Location
	location := tour.Location.City + ", " + tour.Location.Country

	// Schedule info
	var nextDate time.Time
	var availableSeats int
	if len(tour.Schedules) > 0 {
		nextSchedule := tour.Schedules[0]
		nextDate = nextSchedule.StartDate
		availableSeats = nextSchedule.Quota - nextSchedule.BookedCount
	}

	return dto.TourCardResponse{
		ID:             tour.ID,
		Slug:           tour.Slug,
		Name:           tour.Name,
		Description:    tour.Description,
		ImageURL:       imageURL,
		Price:          tour.BasePrice,
		Rating:         rating,
		ReviewCount:    reviewCount,
		Location:       location,
		Date:           nextDate,
		AvailableSeats: availableSeats,
	}
}

func (s *tourService) toDetailResponse(tour *entity.Tour) *dto.TourDetailResponse {
	// Rating
	rating, reviewCount := s.calculateRating(tour.Reviews)

	// Images
	var images []dto.ImageResponse
	for _, img := range tour.Images {
		images = append(images, dto.ImageResponse{
			ID:       img.ID,
			ImageURL: img.ImageURL,
			IsMain:   img.IsMain,
		})
	}

	// Categories
	var categories []dto.CategoryResponse
	for _, cat := range tour.Categories {
		categories = append(categories, dto.CategoryResponse{
			ID:   cat.ID,
			Name: cat.Name,
		})
	}

	// Itineraries
	var itineraries []dto.ItineraryResponse
	for _, itin := range tour.Itineraries {
		itineraries = append(itineraries, dto.ItineraryResponse{
			DayNumber:   itin.DayNumber,
			Title:       itin.Title,
			Description: itin.Description,
		})
	}

	// Schedules
	var schedules []dto.ScheduleResponse
	for _, schedule := range tour.Schedules {
		price := tour.BasePrice
		if schedule.PriceOverride > 0 {
			price = schedule.PriceOverride
		}

		schedules = append(schedules, dto.ScheduleResponse{
			ID:          schedule.ID,
			StartDate:   schedule.StartDate,
			EndDate:     schedule.EndDate,
			Price:       price,
			Quota:       schedule.Quota,
			BookedCount: schedule.BookedCount,
			Available:   schedule.Quota - schedule.BookedCount,
			Status:      schedule.Status,
		})
	}

	// Reviews
	var reviews []dto.ReviewResponse
	for _, rev := range tour.Reviews {
		reviews = append(reviews, dto.ReviewResponse{
			ID:        rev.ID,
			User:      dto.ReviewUserResponse{Name: rev.User.Name, Email: rev.User.Email},
			Rating:    rev.Rating,
			Comment:   rev.Comment,
			CreatedAt: rev.CreatedAt,
		})
	}

	return &dto.TourDetailResponse{
		ID:          tour.ID,
		Slug:        tour.Slug,
		Name:        tour.Name,
		Description: tour.Description,
		BasePrice:   tour.BasePrice,
		Rating:      rating,
		ReviewCount: reviewCount,
		Location:    dto.LocationResponse{City: tour.Location.City, Country: tour.Location.Country},
		Images:      images,
		Categories:  categories,
		Itineraries: itineraries,
		Schedules:   schedules,
		Reviews:     reviews,
	}
}

func (s *tourService) calculateRating(reviews []entity.Review) (float64, int) {
	if len(reviews) == 0 {
		return 0, 0
	}

	var sum int
	for _, r := range reviews {
		sum += r.Rating
	}

	avg := float64(sum) / float64(len(reviews))
	return math.Round(avg*10) / 10, len(reviews)
}

func (s *tourService) getMainImage(images []entity.TourImage) string {
	for _, img := range images {
		if img.IsMain {
			return img.ImageURL
		}
	}

	if len(images) > 0 {
		return images[0].ImageURL
	}

	return ""
}
