// Package models définit les types du domaine métier de la plateforme
// e-commerce : utilisateurs, produits, panier et commandes.
package models

import "time"

// VATRate est le taux de TVA appliqué à tous les produits pour calculer
// le prix TTC à partir du prix HT stocké en base.
const VATRate = 0.20

// OrderStatus représente le statut d'une commande.
type OrderStatus string

const (
	StatusPending   OrderStatus = "en_attente"
	StatusPaid      OrderStatus = "payé"
	StatusShipping  OrderStatus = "en_cours_de_livraison"
	StatusDelivered OrderStatus = "livré"
	StatusCancelled OrderStatus = "annulé"
)

// User représente un compte (client ou administrateur).
type User struct {
	ID           int64
	Email        string
	PasswordHash string
	IsAdmin      bool
	IsConfirmed  bool

	ConfirmationCode      string
	ConfirmationExpiresAt *time.Time
	ResetToken            string
	ResetTokenExpiresAt   *time.Time

	CreatedAt time.Time
}

// Product représente un produit du catalogue.
type Product struct {
	ID          int64
	BusinessID  string
	Name        string
	Description string
	Category    string
	PriceHT     float64
	CreatedAt   time.Time
}

// PriceTTC renvoie le prix TTC du produit, calculé à partir du prix HT
// et du taux de TVA global de la plateforme.
func (p Product) PriceTTC() float64 {
	return p.PriceHT * (1 + VATRate)
}

// CartItem représente une ligne de panier : un produit et sa quantité.
type CartItem struct {
	ID        int64
	CartID    int64
	ProductID int64
	Product   Product
	Quantity  int
}

// LineTotalTTC renvoie le total TTC de la ligne (prix TTC * quantité).
func (ci CartItem) LineTotalTTC() float64 {
	return ci.Product.PriceTTC() * float64(ci.Quantity)
}

// Cart représente le panier courant d'un utilisateur. Chaque utilisateur
// possède un unique panier, toujours mis à jour en place.
type Cart struct {
	ID         int64
	BusinessID string
	UserID     int64
	Items      []CartItem
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// TotalTTC renvoie le total TTC de l'ensemble du panier.
func (c Cart) TotalTTC() float64 {
	total := 0.0
	for _, item := range c.Items {
		total += item.LineTotalTTC()
	}
	return total
}

// OrderItem représente une ligne de commande : une copie figée du produit
// et de son prix au moment de la commande.
type OrderItem struct {
	ID          int64
	OrderID     int64
	ProductID   int64
	Product     Product
	Quantity    int
	UnitPriceHT float64
}

// LineTotalTTC renvoie le total TTC de la ligne, à partir du prix figé
// au moment de la commande (et non du prix courant du produit).
func (oi OrderItem) LineTotalTTC() float64 {
	return oi.UnitPriceHT * (1 + VATRate) * float64(oi.Quantity)
}

// Order représente une commande passée par un utilisateur.
type Order struct {
	ID           int64
	BusinessID   string
	UserID       int64
	Status       OrderStatus
	CancelReason string
	Items        []OrderItem
	CreatedAt    time.Time
}

// TotalTTC renvoie le total TTC de la commande.
func (o Order) TotalTTC() float64 {
	total := 0.0
	for _, item := range o.Items {
		total += item.LineTotalTTC()
	}
	return total
}

// Session représente une session d'authentification active, identifiée
// par un token opaque envoyé au client lors de la connexion.
type Session struct {
	Token     string
	UserID    int64
	CreatedAt time.Time
	ExpiresAt time.Time
}
