package store

import (
	"context"
	"database/sql"

	"go-project/internal/models"
)

// CartStore donne accès au panier (unique par utilisateur) en base.
type CartStore struct {
	db *sql.DB
}

func NewCartStore(db *sql.DB) *CartStore {
	return &CartStore{db: db}
}

// GetByUserID récupère le panier d'un utilisateur (sans ses lignes).
// Retourne sql.ErrNoRows si l'utilisateur n'a pas encore de panier.
func (s *CartStore) GetByUserID(ctx context.Context, userID int64) (models.Cart, error) {
	var c models.Cart
	err := s.db.QueryRowContext(ctx, `
		SELECT id, business_id, user_id, created_at, updated_at FROM carts WHERE user_id = $1
	`, userID).Scan(&c.ID, &c.BusinessID, &c.UserID, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// Create crée le panier (vide) d'un utilisateur, avec l'identifiant
// métier fourni. Chaque utilisateur ne peut avoir qu'un seul panier
// (contrainte UNIQUE sur user_id).
func (s *CartStore) Create(ctx context.Context, businessID string, userID int64) (models.Cart, error) {
	var c models.Cart
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO carts (business_id, user_id) VALUES ($1, $2)
		RETURNING id, business_id, user_id, created_at, updated_at
	`, businessID, userID).Scan(&c.ID, &c.BusinessID, &c.UserID, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// ListItems charge les lignes d'un panier avec le détail des produits.
func (s *CartStore) ListItems(ctx context.Context, cartID int64) ([]models.CartItem, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT ci.id, ci.cart_id, ci.quantity,
		       p.id, p.business_id, p.name, p.description, p.category, p.price_ht, p.created_at
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
		ORDER BY p.name
	`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.CartItem
	for rows.Next() {
		var item models.CartItem
		if err := rows.Scan(
			&item.ID, &item.CartID, &item.Quantity,
			&item.Product.ID, &item.Product.BusinessID, &item.Product.Name,
			&item.Product.Description, &item.Product.Category, &item.Product.PriceHT, &item.Product.CreatedAt,
		); err != nil {
			return nil, err
		}
		item.ProductID = item.Product.ID
		items = append(items, item)
	}
	return items, rows.Err()
}

// AddItem ajoute une quantité d'un produit au panier : si le produit est
// déjà présent, la quantité est cumulée. Met aussi à jour la date de
// dernière modification du panier.
func (s *CartStore) AddItem(ctx context.Context, cartID, productID int64, quantity int) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO cart_items (cart_id, product_id, quantity)
			VALUES ($1, $2, $3)
			ON CONFLICT (cart_id, product_id) DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
		`, cartID, productID, quantity); err != nil {
			return err
		}
		return touchCart(ctx, tx, cartID)
	})
}

// SetItemQuantity remplace la quantité d'une ligne de panier existante.
// Retourne sql.ErrNoRows si le produit n'est pas dans le panier.
func (s *CartStore) SetItemQuantity(ctx context.Context, cartID, productID int64, quantity int) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE cart_items SET quantity = $1 WHERE cart_id = $2 AND product_id = $3
		`, quantity, cartID, productID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return sql.ErrNoRows
		}
		return touchCart(ctx, tx, cartID)
	})
}

// RemoveItem supprime une ligne de panier. Retourne sql.ErrNoRows si le
// produit n'est pas dans le panier.
func (s *CartStore) RemoveItem(ctx context.Context, cartID, productID int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			DELETE FROM cart_items WHERE cart_id = $1 AND product_id = $2
		`, cartID, productID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return sql.ErrNoRows
		}
		return touchCart(ctx, tx, cartID)
	})
}

func touchCart(ctx context.Context, tx *sql.Tx, cartID int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE carts SET updated_at = now() WHERE id = $1`, cartID)
	return err
}

// inTx exécute fn dans une transaction : commit si fn réussit, rollback sinon.
func (s *CartStore) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
