package links

import (
	"time"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

type shortenLinkPayload struct {
	OriginalURL string  `json:"original_url" validate:"required,url,max=2048"`
	ShortCode   *string `json:"short_code" validate:"omitempty,min=3,max=50"`
}

type updateLinkPayload struct {
	OriginalURL *string `json:"original_url" validate:"omitempty,url,max=2048"`
	IsActive    *bool   `json:"is_active"`
}

type setLinkStatusPayload struct {
	IsActive *bool `json:"is_active" validate:"required"`
}

type LinkResponse struct {
	ID          int64     `json:"id"`
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	IsActive    bool      `json:"is_active"`
	TotalClicks *int64    `json:"total_clicks,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PaginatedLinksResponse struct {
	Items  []LinkResponse `json:"items"`
	Total  int64          `json:"total"`
	Limit  int32          `json:"limit"`
	Offset int32          `json:"offset"`
}

func toLinkResponse(l repo.Link) LinkResponse {
	return LinkResponse{
		ID:          l.ID,
		ShortCode:   l.ShortCode,
		OriginalURL: l.OriginalUrl,
		IsActive:    l.IsActive,
		CreatedAt:   l.CreatedAt,
		UpdatedAt:   l.UpdatedAt,
	}
}

func toLinkResponses(items []repo.Link) []LinkResponse {
	res := make([]LinkResponse, len(items))
	for i, l := range items {
		res[i] = toLinkResponse(l)
	}
	return res
}

// func toLinkWithClicksResponses(items []repo.GetLinksWithClickCountsByUserIDRow) []LinkResponse {
// 	res := make([]LinkResponse, len(items))
// 	for i, l := range items {
// 		clicks := l.TotalClicks
// 		res[i] = LinkResponse{
// 			ID:          l.ID,
// 			ShortCode:   l.ShortCode,
// 			OriginalURL: l.OriginalUrl,
// 			IsActive:    l.IsActive,
// 			TotalClicks: &clicks,
// 			CreatedAt:   l.CreatedAt,
// 			UpdatedAt:   l.UpdatedAt,
// 		}
// 	}
// 	return res
// }
