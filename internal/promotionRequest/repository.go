package promotionrequest

import (
	"golangpdf/pkg/database"
)

type IPromotionRequestRepository interface{}

type PromotionRequestRepository struct {
	db *database.Database
}

func NewPromotionRequestRepository(db *database.Database) IPromotionRequestRepository {
	return &PromotionRequestRepository{db}
}
