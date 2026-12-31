package store

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/lib/pq"

	"go-project/internal/models"
)

// ProductStore donne accès au catalogue produits en base.
type ProductStore struct {
	db *sql.DB
}

func NewProductStore(db *sql.DB) *ProductStore {
	return &ProductStore{db: db}
}

// ProductSearch décrit les critères de recherche optionnels sur le
// catalogue. Un champ laissé à sa valeur zéro (ou nil) n'est pas filtré.
type ProductSearch struct {
	Name        string
	Description string
	Category    string
	PriceHT     *float64
	PriceTTC    *float64
}

// Search renvoie les produits correspondant aux critères fournis (ET
// logique entre les critères renseignés).
func (s *ProductStore) Search(ctx context.Context, f ProductSearch) ([]models.Product, error) {
	var where []string
	var args []any

	addArg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}

	if f.Name != "" {
		where = append(where, "name ILIKE "+addArg("%"+f.Name+"%"))
	}
	if f.Description != "" {
		where = append(where, "description ILIKE "+addArg("%"+f.Description+"%"))
	}
	if f.Category != "" {
		where = append(where, "category ILIKE "+addArg("%"+f.Category+"%"))
	}
	if f.PriceHT != nil {
		where = append(where, "price_ht = "+addArg(*f.PriceHT))
	}
	if f.PriceTTC != nil {
		vatPlaceholder := addArg(models.VATRate)
		pricePlaceholder := addArg(*f.PriceTTC)
		where = append(where, "ROUND(price_ht * (1 + "+vatPlaceholder+"::numeric), 2) = "+pricePlaceholder+"::numeric")
	}

	query := "SELECT id, business_id, name, description, category, price_ht, created_at FROM products"
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY name"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.BusinessID, &p.Name, &p.Description, &p.Category, &p.PriceHT, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

// GetByBusinessID récupère un produit par son identifiant métier
// (ex: PDT-7D2K8N). Retourne sql.ErrNoRows si aucun produit ne correspond.
func (s *ProductStore) GetByBusinessID(ctx context.Context, businessID string) (models.Product, error) {
	var p models.Product
	err := s.db.QueryRowContext(ctx, `
		SELECT id, business_id, name, description, category, price_ht, created_at
		FROM products WHERE business_id = $1
	`, businessID).Scan(&p.ID, &p.BusinessID, &p.Name, &p.Description, &p.Category, &p.PriceHT, &p.CreatedAt)
	return p, err
}

// Create insère un nouveau produit avec l'identifiant métier fourni.
func (s *ProductStore) Create(ctx context.Context, businessID, name, description, category string, priceHT float64) (models.Product, error) {
	var p models.Product
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO products (business_id, name, description, category, price_ht)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, business_id, name, description, category, price_ht, created_at
	`, businessID, name, description, category, priceHT).Scan(
		&p.ID, &p.BusinessID, &p.Name, &p.Description, &p.Category, &p.PriceHT, &p.CreatedAt,
	)
	return p, err
}

// IsUniqueViolation indique si err correspond à une violation de
// contrainte d'unicité PostgreSQL (code 23505), par exemple une
// collision d'identifiant métier.
func IsUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return err != nil && errors.As(err, &pqErr) && pqErr.Code == "23505"
}
