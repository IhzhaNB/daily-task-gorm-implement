package dto

import "time"

type ResponseUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Pagination struct {
	CurrentPage  int   `json:"current_page"`
	Limit        int   `json:"limit"`
	TotalPages   int   `json:"total_pages"`
	TotalRecords int64 `json:"total_records"`
}

type TourCardResponse struct {
	ID             uint      `json:"id"`
	Slug           string    `json:"slug"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	Price          float64   `json:"price"`
	Rating         float64   `json:"rating"`
	ReviewCount    int       `json:"review_count"`
	Location       string    `json:"location"`
	Date           time.Time `json:"date"`
	AvailableSeats int       `json:"available_seats"`
}

type TourDetailResponse struct {
	ID          uint                `json:"id"`
	Slug        string              `json:"slug"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	BasePrice   float64             `json:"base_price"`
	Rating      float64             `json:"rating"`
	ReviewCount int                 `json:"review_count"`
	Location    LocationResponse    `json:"location"`
	Images      []ImageResponse     `json:"images"`
	Categories  []CategoryResponse  `json:"categories"`
	Itineraries []ItineraryResponse `json:"itineraries"`
	Schedules   []ScheduleResponse  `json:"schedules"`
	Reviews     []ReviewResponse    `json:"reviews"`
}

type LocationResponse struct {
	City    string `json:"city"`
	Country string `json:"country"`
}

type ImageResponse struct {
	ID       uint   `json:"id"`
	ImageURL string `json:"image_url"`
	IsMain   bool   `json:"is_main"`
}

type CategoryResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type ItineraryResponse struct {
	DayNumber   int    `json:"day_number"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type ScheduleResponse struct {
	ID          uint      `json:"id"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Price       float64   `json:"price"`
	Quota       int       `json:"quota"`
	BookedCount int       `json:"booked_count"`
	Available   int       `json:"available"`
	Status      string    `json:"status"`
}

type ReviewResponse struct {
	ID        uint               `json:"id"`
	User      ReviewUserResponse `json:"user"`
	Rating    int                `json:"rating"`
	Comment   string             `json:"comment"`
	CreatedAt time.Time          `json:"created_at"`
}

type ReviewUserResponse struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
