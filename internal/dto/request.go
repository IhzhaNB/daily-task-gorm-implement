package dto

type TourFilterRequest struct {
	Page   int    `form:"page" binding:"min=1"`
	Limit  int    `form:"limit" binding:"min=1,max=100"`
	Search string `form:"search"`
	Date   string `form:"date"`
	SortBy string `form:"sort_by" binding:"omitempty,oneof=price_low price_high name_asc name_desc date_asc date_desc"`
}
