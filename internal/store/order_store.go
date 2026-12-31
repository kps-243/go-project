package store

import (
	"context"
	"database/sql"

	"github.com/lib/pq"

	"go-project/internal/models"
)

// OrderStore donne accès aux commandes en base.
type OrderStore struct {
	db *sql.DB
}

func NewOrderStore(db *sql.DB) *OrderStore {
	return &OrderStore{db: db}
}

// CreateFromCart transforme le panier (cartID, dont les lignes sont
// passées dans items) en commande payée : insertion de la commande et de
// ses lignes (avec le prix HT figé au moment de l'achat), puis vidage du
// panier. Le tout est fait dans une seule transaction.
func (s *OrderStore) CreateFromCart(ctx context.Context, businessID string, userID, cartID int64, items []models.CartItem) (models.Order, error) {
	var order models.Order

	err := s.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `
			INSERT INTO orders (business_id, user_id, status)
			VALUES ($1, $2, $3)
			RETURNING id, business_id, user_id, status, cancel_reason, created_at
		`, businessID, userID, models.StatusPaid).Scan(
			&order.ID, &order.BusinessID, &order.UserID, &order.Status, &order.CancelReason, &order.CreatedAt,
		)
		if err != nil {
			return err
		}

		order.Items = make([]models.OrderItem, 0, len(items))
		for _, item := range items {
			var orderItem models.OrderItem
			err := tx.QueryRowContext(ctx, `
				INSERT INTO order_items (order_id, product_id, quantity, unit_price_ht)
				VALUES ($1, $2, $3, $4)
				RETURNING id
			`, order.ID, item.ProductID, item.Quantity, item.Product.PriceHT).Scan(&orderItem.ID)
			if err != nil {
				return err
			}
			orderItem.OrderID = order.ID
			orderItem.ProductID = item.ProductID
			orderItem.Product = item.Product
			orderItem.Quantity = item.Quantity
			orderItem.UnitPriceHT = item.Product.PriceHT
			order.Items = append(order.Items, orderItem)
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cartID); err != nil {
			return err
		}
		return touchCart(ctx, tx, cartID)
	})

	return order, err
}

// ListByUser renvoie les commandes d'un utilisateur (les plus récentes
// d'abord), avec le détail de leurs lignes.
func (s *OrderStore) ListByUser(ctx context.Context, userID int64) ([]models.Order, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, business_id, user_id, status, cancel_reason, created_at
		FROM orders WHERE user_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}

	var orders []models.Order
	orderIndex := make(map[int64]int)
	var orderIDs []int64
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.BusinessID, &o.UserID, &o.Status, &o.CancelReason, &o.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		orderIndex[o.ID] = len(orders)
		orderIDs = append(orderIDs, o.ID)
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	if len(orderIDs) == 0 {
		return orders, nil
	}

	itemRows, err := s.db.QueryContext(ctx, `
		SELECT oi.order_id, oi.quantity, oi.unit_price_ht,
		       p.id, p.business_id, p.name, p.description, p.category, p.price_ht, p.created_at
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = ANY($1)
		ORDER BY oi.id
	`, pq.Array(orderIDs))
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var orderID int64
		var item models.OrderItem
		if err := itemRows.Scan(
			&orderID, &item.Quantity, &item.UnitPriceHT,
			&item.Product.ID, &item.Product.BusinessID, &item.Product.Name,
			&item.Product.Description, &item.Product.Category, &item.Product.PriceHT, &item.Product.CreatedAt,
		); err != nil {
			return nil, err
		}
		item.ProductID = item.Product.ID
		idx := orderIndex[orderID]
		orders[idx].Items = append(orders[idx].Items, item)
	}
	return orders, itemRows.Err()
}

// inTx exécute fn dans une transaction : commit si fn réussit, rollback sinon.
func (s *OrderStore) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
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
