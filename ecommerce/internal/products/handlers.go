package products

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/sharleen/ecommerce/internal/json"
)

type handler struct {
	service Service
}

func NewHandler (service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError )
		return
	}

	json.Write(w, http.StatusOK, products)
}

func(h *handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	productIdString := chi.URLParam(r, "id")
	productId, err := strconv.ParseInt(productIdString, 10, 64)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadGateway)
		return
	}

	product, err := h.service.GetProduct(r.Context(), productId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "product not found", http.StatusNotFound)
			return
		}

		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, product)
}

