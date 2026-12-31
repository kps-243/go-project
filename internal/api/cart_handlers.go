package api

import (
	"database/sql"
	"net/http"

	"go-project/internal/idgen"
	"go-project/internal/models"
	"go-project/internal/store"
)

type cartItemResponse struct {
	Product      productResponse `json:"product"`
	Quantity     int             `json:"quantity"`
	LineTotalTTC float64         `json:"line_total_ttc"`
}

type cartResponse struct {
	BusinessID string             `json:"business_id"`
	Items      []cartItemResponse `json:"items"`
	TotalTTC   float64            `json:"total_ttc"`
}

func toCartResponse(cart models.Cart) cartResponse {
	items := make([]cartItemResponse, 0, len(cart.Items))
	for _, item := range cart.Items {
		items = append(items, cartItemResponse{
			Product:      toProductResponse(item.Product),
			Quantity:     item.Quantity,
			LineTotalTTC: item.LineTotalTTC(),
		})
	}
	return cartResponse{
		BusinessID: cart.BusinessID,
		Items:      items,
		TotalTTC:   cart.TotalTTC(),
	}
}

// getOrCreateCart renvoie le panier de l'utilisateur, en le créant (avec
// un nouvel identifiant métier BSK-xxxxxx) s'il n'en a pas encore.
func (a *API) getOrCreateCart(r *http.Request, userID int64) (models.Cart, error) {
	cart, err := a.Carts.GetByUserID(r.Context(), userID)
	if err == nil {
		return cart, nil
	}
	if err != sql.ErrNoRows {
		return models.Cart{}, err
	}

	const maxAttempts = 5
	for attempt := 0; attempt < maxAttempts; attempt++ {
		businessID := idgen.New(idgen.PrefixCart)
		cart, err = a.Carts.Create(r.Context(), businessID, userID)
		if err == nil || !store.IsUniqueViolation(err) {
			return cart, err
		}
	}
	return models.Cart{}, err
}

// loadCart recharge le panier (avec ses lignes) de l'utilisateur.
func (a *API) loadCart(r *http.Request, userID int64) (models.Cart, error) {
	cart, err := a.getOrCreateCart(r, userID)
	if err != nil {
		return models.Cart{}, err
	}
	items, err := a.Carts.ListItems(r.Context(), cart.ID)
	if err != nil {
		return models.Cart{}, err
	}
	cart.Items = items
	return cart, nil
}

// handleGetCart renvoie le panier courant de l'utilisateur authentifié.
// GET /cart
func (a *API) handleGetCart(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r)

	cart, err := a.loadCart(r, user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCartResponse(cart))
}

type addCartItemRequest struct {
	ProductBusinessID string `json:"product_business_id"`
	Quantity          int    `json:"quantity"`
}

// handleAddCartItem ajoute un produit (ou une quantité supplémentaire
// s'il est déjà présent) au panier de l'utilisateur authentifié.
// POST /cart/items
func (a *API) handleAddCartItem(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r)

	var req addCartItemRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	if req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "la quantité doit être positive")
		return
	}

	product, err := a.Products.GetByBusinessID(r.Context(), req.ProductBusinessID)
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "produit introuvable")
			return
		}
		writeInternalError(w, err)
		return
	}

	cart, err := a.getOrCreateCart(r, user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	if err := a.Carts.AddItem(r.Context(), cart.ID, product.ID, req.Quantity); err != nil {
		writeInternalError(w, err)
		return
	}

	updated, err := a.loadCart(r, user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCartResponse(updated))
}

type setCartItemQuantityRequest struct {
	Quantity int `json:"quantity"`
}

// handleSetCartItemQuantity modifie la quantité d'un produit déjà présent
// dans le panier de l'utilisateur authentifié.
// PATCH /cart/items/{businessID}
func (a *API) handleSetCartItemQuantity(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r)
	businessID := r.PathValue("businessID")

	var req setCartItemQuantityRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	if req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "la quantité doit être positive (utilisez DELETE pour retirer le produit)")
		return
	}

	product, err := a.Products.GetByBusinessID(r.Context(), businessID)
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "produit introuvable")
			return
		}
		writeInternalError(w, err)
		return
	}

	cart, err := a.getOrCreateCart(r, user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	if err := a.Carts.SetItemQuantity(r.Context(), cart.ID, product.ID, req.Quantity); err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "ce produit n'est pas dans le panier")
			return
		}
		writeInternalError(w, err)
		return
	}

	updated, err := a.loadCart(r, user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCartResponse(updated))
}

// handleRemoveCartItem retire un produit du panier de l'utilisateur
// authentifié, quelle que soit sa quantité.
// DELETE /cart/items/{businessID}
func (a *API) handleRemoveCartItem(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r)
	businessID := r.PathValue("businessID")

	product, err := a.Products.GetByBusinessID(r.Context(), businessID)
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "produit introuvable")
			return
		}
		writeInternalError(w, err)
		return
	}

	cart, err := a.getOrCreateCart(r, user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	if err := a.Carts.RemoveItem(r.Context(), cart.ID, product.ID); err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "ce produit n'est pas dans le panier")
			return
		}
		writeInternalError(w, err)
		return
	}

	updated, err := a.loadCart(r, user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCartResponse(updated))
}
