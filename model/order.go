package model

import "time"

//DATABASE MODELS

type Order struct {
	ID         int         `json:"id"          db:"id"`
	CustomerID int         `json:"customer_id" db:"customer_id"`
	Status     string      `json:"status"      db:"status"`
	CreatedAt  time.Time   `json:"created_at"  db:"created_at"`
	Items      []OrderItem `json:"items,omitempty"`
}

type OrderItem struct {
	ID        int `json:"id"         db:"id"`
	OrderID   int `json:"order_id"   db:"order_id"`
	ProductID int `json:"product_id" db:"product_id"`
	Quantity  int `json:"qty"        db:"qty"`
}

//REQUEST MODELS

type CreateOrderRequest struct {
	CustomerID int                      `json:"customer_id" binding:"required"      validate:"gt=0"`
	Items      []CreateOrderItemRequest `json:"items"       binding:"required,min=1" validate:"dive"`
}

type CreateOrderItemRequest struct {
	ProductID int `json:"product_id" binding:"required" validate:"gt=0"`
	Quantity  int `json:"qty"        binding:"required" validate:"gt=0"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required" validate:"oneof=pending confirmed shipped delivered cancelled"`
}
