// Package api expose l'API HTTP de la plateforme (net/http pur).
package api

import (
	"net/http"

	"go-project/internal/store"
)

// API regroupe les dépendances (repositories) utilisées par les handlers.
type API struct {
	Users    *store.UserStore
	Sessions *store.SessionStore
	Products *store.ProductStore
	Carts    *store.CartStore
	Orders   *store.OrderStore
}

// NewRouter construit le routeur HTTP de l'application.
func (a *API) NewRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handleHealth)

	mux.HandleFunc("POST /auth/register", a.handleRegister)
	mux.HandleFunc("POST /auth/confirm", a.handleConfirm)
	mux.HandleFunc("POST /auth/login", a.handleLogin)
	mux.HandleFunc("POST /auth/forgot-password", a.handleForgotPassword)
	mux.HandleFunc("POST /auth/reset-password", a.handleResetPassword)

	mux.Handle("GET /me", a.requireAuth(http.HandlerFunc(a.handleMe)))

	mux.HandleFunc("GET /products", a.handleSearchProducts)
	mux.Handle("POST /products", a.requireAdmin(http.HandlerFunc(a.handleCreateProduct)))

	mux.Handle("GET /cart", a.requireAuth(http.HandlerFunc(a.handleGetCart)))
	mux.Handle("POST /cart/items", a.requireAuth(http.HandlerFunc(a.handleAddCartItem)))
	mux.Handle("PATCH /cart/items/{businessID}", a.requireAuth(http.HandlerFunc(a.handleSetCartItemQuantity)))
	mux.Handle("DELETE /cart/items/{businessID}", a.requireAuth(http.HandlerFunc(a.handleRemoveCartItem)))

	mux.Handle("POST /checkout", a.requireAuth(http.HandlerFunc(a.handleCheckout)))
	mux.Handle("GET /orders", a.requireAuth(http.HandlerFunc(a.handleListOrders)))

	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
