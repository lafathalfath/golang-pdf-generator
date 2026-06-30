package promotionrequest

import (
	"golangpdf/config"
	"golangpdf/pkg/database"

	"github.com/go-chi/chi/v5"
)

type Module struct {
	handler *PromotionRequestHandler
}

func NewModule(db *database.Database, cfg *config.Config) *Module {
	repo := NewPromotionRequestRepository(db)
	svc := NewPromotionRequestService(repo)
	handler := NewPromotionRequestHandler(svc)

	return &Module{
		handler: handler,
	}
}

func (m *Module) RegisterRoutes(r chi.Router) {
	r.Route("/api/test", func(r chi.Router) {
		r.Get("/", m.handler.Test)
	})
	r.Route("/api/promotion-request", func(r chi.Router) {
	r.Get("/print", m.handler.PrintForm)
	})
}