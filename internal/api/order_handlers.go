package api

import (
	"net/http"
	"time"

	"go-project/internal/idgen"
	"go-project/internal/models"
	"go-project/internal/store"
)

type orderItemResponse struct {
	Product      productResponse `json:"product"`
	Quantity     int             `json:"quantity"`
	UnitPriceHT  float64         `json:"unit_price_ht"`
	LineTotalTTC float64         `json:"line_total_ttc"`
}

type orderResponse struct {
	BusinessID   string              `json:"business_id"`
	Status       models.OrderStatus  `json:"status"`
	CancelReason string              `json:"cancel_reason,omitempty"`
	CreatedAt    time.Time           `json:"created_at"`
	Items        []orderItemResponse `json:"items"`
	TotalTTC     float64             `json:"total_ttc"`
}

func toOrderResponse(o models.Order) orderResponse {
	items := make([]orderItemResponse, 0, len(o.Items))
	for _, item := range o.Items {
		items = append(items, orderItemResponse{
			Product:      toProductResponse(item.Product),
			Quantity:     item.Quantity,
			UnitPriceHT:  item.UnitPriceHT,
			LineTotalTTC: item.LineTotalTTC(),
		})
	}
	return orderResponse{
		BusinessID:   o.BusinessID,
		Status:       o.Status,
		CancelReason: o.CancelReason,
		CreatedAt:    o.CreatedAt,
		Items:        items,
		TotalTTC:     o.TotalTTC(),
	}
}

type checkoutRequest struct {
	CardNumber string `json:"card_number"`
	ExpiryDate string `json:"expiry_date"`
	CVC        string `json:"cvc"`
}

// handleCheckout paie le panier courant de l'utilisateur authentifié et
// le transforme en commande (statut "payé"), puis vide le panier.
// POST /checkout
func (a *API) handleCheckout(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r)

	var req checkoutRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	if err := validateCard(req.CardNumber, req.ExpiryDate, req.CVC); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cart, err := a.loadCart(r, user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if len(cart.Items) == 0 {
		writeError(w, http.StatusBadRequest, "le panier est vide")
		return
	}

	const maxAttempts = 5
	var order models.Order
	for attempt := 0; attempt < maxAttempts; attempt++ {
		businessID := idgen.New(idgen.PrefixOrder)
		order, err = a.Orders.CreateFromCart(r.Context(), businessID, user.ID, cart.ID, cart.Items)
		if err == nil || !store.IsUniqueViolation(err) {
			break
		}
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toOrderResponse(order))
}

// handleListOrders renvoie les commandes de l'utilisateur authentifié.
// GET /orders
func (a *API) handleListOrders(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r)

	orders, err := a.Orders.ListByUser(r.Context(), user.ID)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	results := make([]orderResponse, 0, len(orders))
	for _, o := range orders {
		results = append(results, toOrderResponse(o))
	}
	writeJSON(w, http.StatusOK, results)
}
