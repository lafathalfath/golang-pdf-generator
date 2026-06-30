package promotionrequest

import (
	"fmt"
	"golangpdf/pkg/response"
	"net/http"

	"github.com/rs/zerolog/log"
)

type PromotionRequestHandler struct {
	svc IPromotionRequestService
}

func NewPromotionRequestHandler(svc IPromotionRequestService) *PromotionRequestHandler {
	return &PromotionRequestHandler{svc: svc}
}

func (h *PromotionRequestHandler) Test(w http.ResponseWriter, r *http.Request) {
	response.WriteResponse(w, nil, "test")
}

// Print godoc
// @Summary      Print form to pdf
// @Tags         PromotionRequest
// @Accept       json
// @Produce      application/pdf
// @Success      200	{file}		FPS-BSD-2026-01-02.pdf		"Promotion Request Form pdf file"
// @Failure      400	{object} 	response.Response
// @Failure      409	{object}  	response.Response
// @Failure      500	{object}  	response.Response
// @Router       /api/promotion-request/print [get]
func (h *PromotionRequestHandler) PrintForm(w http.ResponseWriter, r *http.Request) {
	pdfBytes, filename, err := h.svc.PrintForm(r.Context())
	if err != nil {
		response.WriteResponse(w, err, nil)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	if _, err := w.Write(pdfBytes); err != nil {
		log.Error().Err(err).Msg("failed to write export data")
	}
}
