package httpresponse

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	w   http.ResponseWriter
	log *logger.Logger
}

func NewHTTPResponseHandler(
	w http.ResponseWriter,
	log *logger.Logger,
) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		w:   w,
		log: log,
	}
}

func (h *HTTPResponseHandler) PanicResponse(p any, message string) {
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(message, zap.Error(err))

	response := map[string]any{
		"error": err.Error(),
		"message": message,
	}

	h.w.WriteHeader(http.StatusInternalServerError)
	if err := json.NewEncoder(h.w).Encode(response); err != nil {
		h.log.Error("write HTTP error", zap.Error(err))
	}
}
