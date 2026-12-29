package rhealth

import (
	"log"
	"net/http"

	rhandler "github.com/sea-ocean-star/catalog-service/internal/app/handler/http"
)

type handler struct{}

func NewHandler() rhandler.Health {
	return &handler{}
}

func (h *handler) LastCheck(w http.ResponseWriter, r *http.Request) {
	if _, err := w.Write([]byte("ok")); err != nil {
		log.Printf("Ошибка при записи в тело ответа %v", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}
