package dataservice

import (
	"context"
	"log"
	"order-service/model"

	"github.com/jmoiron/sqlx"
)

type DataStore struct {
	DB *sqlx.DB
}

func NewDataStore(db *sqlx.DB) *DataStore {
	return &DataStore{DB: db}
}

// CreateOrder saves the order and items in an atomic transaction
func (s *DataStore) CreateOrder(ctx context.Context, order *model.Order) (int64, error) {
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		return 0, err
	}

	// 1. Save order header
	res, err := tx.ExecContext(ctx,
		"INSERT INTO orders (customer_id, status) VALUES (?, ?)",
		order.CustomerID, order.Status)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			log.Printf("rollback error: %v", rbErr)
		}
		return 0, err
	}

	orderID, _ := res.LastInsertId()

	// 2. Save line items
	for _, item := range order.Items {
		_, err := tx.ExecContext(ctx,
			"INSERT INTO order_items (order_id, product_id, qty) VALUES (?, ?, ?)",
			orderID, item.ProductID, item.Quantity)
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				log.Printf("rollback error: %v", rbErr)
			}
			return 0, err
		}
	}

	return orderID, tx.Commit()
}

// GetOrderDetail
func (s *DataStore) GetOrderDetail(ctx context.Context, id int) (*model.Order, error) {
	var order model.Order

	if err := s.DB.GetContext(ctx, &order,
		"SELECT id, customer_id, status, created_at FROM orders WHERE id = ?", id); err != nil {
		return nil, err
	}

	if err := s.DB.SelectContext(ctx, &order.Items,
		"SELECT id, order_id, product_id, qty FROM order_items WHERE order_id = ?", id); err != nil {
		return nil, err
	}

	return &order, nil
}

// UpdateOrderStatus updates the status of an order
func (s *DataStore) UpdateOrderStatus(ctx context.Context, id int, status string) error {
	_, err := s.DB.ExecContext(ctx,
		"UPDATE orders SET status = ? WHERE id = ?",
		status, id)
	return err
}

// ListOrders lists orders with optional customer filter and pagination
func (s *DataStore) ListOrders(ctx context.Context, customerID int, limit, offset int) ([]model.Order, error) {
	var orders []model.Order

	if customerID != 0 {
		err := s.DB.SelectContext(ctx, &orders,
			"SELECT id, customer_id, status, created_at FROM orders WHERE customer_id = ? LIMIT ? OFFSET ?",
			customerID, limit, offset)
		if err != nil {
			return nil, err
		}
	} else {
		err := s.DB.SelectContext(ctx, &orders,
			"SELECT id, customer_id, status, created_at FROM orders LIMIT ? OFFSET ?",
			limit, offset)
		if err != nil {
			return nil, err
		}
	}

	return orders, nil
}

// CustomerExists checks if customer exists in DB
func (s *DataStore) CustomerExists(ctx context.Context, customerID int) (bool, error) {
	var count int
	err := s.DB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM customers WHERE id = ?",
		customerID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ProductExists checks if product exists in DB
func (s *DataStore) ProductExists(ctx context.Context, productID int) (bool, error) {
	var count int
	err := s.DB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM products WHERE id = ?",
		productID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
