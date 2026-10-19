package handler

import(
	"ecommerce-api/internal/model"
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/service"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)


type ProductHandler struct {
	prha *service.ProductService
}

func NewProductHandler(prha *service.ProductService) *ProductHandler {
	return &ProductHandler{prha: prha}
}

func (h *ProductHandler) GetAllProducts(w http.ResponseWriter, r *http.Request){
	products, err := h.prha.GetAll()

	if (err != nil){
		http.Error(w, "mensagem", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)


}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	product, err := h.prha.GetByID(chi.URLParam(r, "id"))

	if err != nil {
		writeProductError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product model.Product

	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, "Dados Inválidos", http.StatusBadRequest)
		return
	}

	if err := h.prha.Create(&product); err != nil {
		writeProductError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	var product model.Product

	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, "Dados Inválidos", http.StatusBadRequest)
		return
	}

	// O id da URL prevalece sobre o do corpo, para não alterar outro produto por engano
	product.ArticleID = chi.URLParam(r, "id")

	if err := h.prha.Update(&product); err != nil {
		writeProductError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	if err := h.prha.Delete(chi.URLParam(r, "id")); err != nil {
		writeProductError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeProductError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrProductNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"erro": err.Error()})
	case errors.Is(err, service.ErrInvalidProduct):
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
	default:
		http.Error(w, "Erro interno no servidor", http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
