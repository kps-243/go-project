package api

import (
	"net/http"
	"strconv"

	"go-project/internal/idgen"
	"go-project/internal/models"
	"go-project/internal/store"
)

type productResponse struct {
	BusinessID  string  `json:"business_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	PriceHT     float64 `json:"price_ht"`
	PriceTTC    float64 `json:"price_ttc"`
}

func toProductResponse(p models.Product) productResponse {
	return productResponse{
		BusinessID:  p.BusinessID,
		Name:        p.Name,
		Description: p.Description,
		Category:    p.Category,
		PriceHT:     p.PriceHT,
		PriceTTC:    p.PriceTTC(),
	}
}

// handleSearchProducts recherche des produits par nom, prix HT, prix TTC,
// description et/ou catégorie, chaque critère étant optionnel.
// GET /products?name=...&description=...&category=...&price=...&price_ttc=...
func (a *API) handleSearchProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	search := store.ProductSearch{
		Name:        q.Get("name"),
		Description: q.Get("description"),
		Category:    q.Get("category"),
	}

	if raw := q.Get("price"); raw != "" {
		price, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "paramètre price invalide")
			return
		}
		search.PriceHT = &price
	}
	if raw := q.Get("price_ttc"); raw != "" {
		price, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "paramètre price_ttc invalide")
			return
		}
		search.PriceTTC = &price
	}

	products, err := a.Products.Search(r.Context(), search)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	results := make([]productResponse, 0, len(products))
	for _, p := range products {
		results = append(results, toProductResponse(p))
	}
	writeJSON(w, http.StatusOK, results)
}

type createProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	PriceHT     float64 `json:"price_ht"`
}

// handleCreateProduct crée un produit (réservé aux administrateurs) et
// lui attribue un identifiant métier unique (PDT-xxxxxx).
// POST /products
func (a *API) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "le nom du produit est requis")
		return
	}
	if req.PriceHT <= 0 {
		writeError(w, http.StatusBadRequest, "le prix HT doit être positif")
		return
	}

	// En cas de collision improbable sur l'identifiant métier généré, on
	// retente avec un nouvel identifiant.
	const maxAttempts = 5
	var product models.Product
	var err error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		businessID := idgen.New(idgen.PrefixProduct)
		product, err = a.Products.Create(r.Context(), businessID, req.Name, req.Description, req.Category, req.PriceHT)
		if err == nil || !store.IsUniqueViolation(err) {
			break
		}
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toProductResponse(product))
}
