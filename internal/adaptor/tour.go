package adaptor

import (
	"net/http"
	"session-28/internal/dto"
	"session-28/internal/usecase"
	"session-28/pkg/utils"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type TourHandler struct {
	service usecase.TourService
}

func NewTourAdaptor(service usecase.TourService) *TourHandler {
	return &TourHandler{service: service}
}

// GetAllTours handles GET /api/v1/tours
func (h *TourHandler) GetAllTours(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	search := r.URL.Query().Get("search")
	date := r.URL.Query().Get("date")
	sortBy := r.URL.Query().Get("sort_by")

	// Validate sortBy parameter
	validSortOptions := map[string]bool{
		"price_low":  true,
		"price_high": true,
		"name_asc":   true,
		"name_desc":  true,
		"date_asc":   true,
		"date_desc":  true,
	}

	if sortBy != "" && !validSortOptions[sortBy] {
		utils.ResponseBadRequest(w, http.StatusBadRequest,
			"Invalid sort_by parameter. Valid options: price_low, price_high, name_asc, name_desc, date_asc, date_desc",
			nil)
		return
	}

	// Build request DTO
	req := dto.TourFilterRequest{
		Page:   page,
		Limit:  limit,
		Search: search,
		Date:   date,
		SortBy: sortBy,
	}

	// Call service
	tours, pagination, err := h.service.GetListTours(ctx, req)
	if err != nil {
		utils.ResponseBadRequest(w, http.StatusInternalServerError,
			"Failed to get tours", err.Error())
		return
	}

	// Return response with pagination
	utils.ResponsePagination(w, http.StatusOK,
		"Tours retrieved successfully", tours, pagination)
}

// GetTourDetail handles GET /api/v1/tours/{id}
func (h *TourHandler) GetTourDetail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse tour ID from URL
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.ResponseBadRequest(w, http.StatusBadRequest,
			"Invalid tour ID", "ID must be a positive integer")
		return
	}

	// Call service
	tour, err := h.service.GetTourDetail(ctx, uint(id))
	if err != nil {
		utils.ResponseBadRequest(w, http.StatusNotFound,
			"Tour not found", nil)
		return
	}

	// Return success response
	utils.ResponseSuccess(w, http.StatusOK,
		"Tour detail retrieved successfully", tour)
}
