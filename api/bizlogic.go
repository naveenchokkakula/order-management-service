package api

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"

	"order-service/dataservice"
	"order-service/model"
	"order-service/queue"
)

var validate = validator.New()

type Service struct {
	Store       *dataservice.DataStore
	KafkaCreate *queue.KafkaProducer
	KafkaUpdate *queue.KafkaProducer
}

func NewService(store *dataservice.DataStore, kafkaCreate, kafkaUpdate *queue.KafkaProducer) *Service {
	return &Service{
		Store:       store,
		KafkaCreate: kafkaCreate,
		KafkaUpdate: kafkaUpdate,
	}
}

// CreateOrder validates, builds order, saves to DB and publishes event
func (s *Service) CreateOrder(ctx context.Context, req *model.CreateOrderRequest) (int64, error) {

	// Step 1: validate request
	if err := validate.Struct(req); err != nil {
		return 0, err
	}

	// Step 2: business validation — customer must exist
	exists, err := s.Store.CustomerExists(ctx, req.CustomerID)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, errors.New("customer does not exist")
	}

	// Step 3: business validation — each product must exist
	for _, item := range req.Items {
		exists, err := s.Store.ProductExists(ctx, item.ProductID)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, errors.New("product does not exist")
		}
	}

	// Step 4: build Order object from request
	order := &model.Order{
		CustomerID: req.CustomerID,
		Status:     "pending",
		Items:      make([]model.OrderItem, len(req.Items)),
	}

	// Step 5: convert request items to order items
	for i, item := range req.Items {
		order.Items[i] = model.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	// Step 6: save to DB
	orderID, err := s.Store.CreateOrder(ctx, order)
	if err != nil {
		return 0, err
	}

	// Step 7: publish Kafka event
	err = s.KafkaCreate.Publish(map[string]interface{}{
		"order_id": orderID,
		"status":   order.Status,
	})
	if err != nil {
		return 0, err
	}

	return orderID, nil
}

// GetOrder fetches order details by ID
func (s *Service) GetOrder(ctx context.Context, id int) (*model.Order, error) {

	// Business validation — id must be valid
	if id <= 0 {
		return nil, errors.New("invalid order id")
	}

	order, err := s.Store.GetOrderDetail(ctx, id)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// UpdateOrderStatus validates status transition and updates
func (s *Service) UpdateOrderStatus(ctx context.Context, id int, req *model.UpdateStatusRequest) error {

	// Step 1: validate request
	if err := validate.Struct(req); err != nil {
		return err
	}

	// Step 2: business validation — id must be valid
	if id <= 0 {
		return errors.New("invalid order id")
	}

	// Step 3: get current order to check status transition
	order, err := s.Store.GetOrderDetail(ctx, id)
	if err != nil {
		return err
	}

	// Step 4: validate status transition
	if !isValidTransition(order.Status, req.Status) {
		return errors.New("invalid status transition from " + order.Status + " to " + req.Status)
	}

	// Step 5: update in DB
	err = s.Store.UpdateOrderStatus(ctx, id, req.Status)
	if err != nil {
		return err
	}

	// Step 6: publish Kafka event
	err = s.KafkaUpdate.Publish(map[string]interface{}{
		"order_id": id,
		"status":   req.Status,
	})
	if err != nil {
		return err
	}

	return nil
}

// ListOrders fetches orders with pagination
func (s *Service) ListOrders(ctx context.Context, customerID, limit, offset int) ([]model.Order, error) {

	// Business validation — limit cannot be more than 100
	if limit > 100 {
		return nil, errors.New("limit cannot be more than 100")
	}

	// Business validation — offset cannot be negative
	if offset < 0 {
		return nil, errors.New("offset cannot be negative")
	}

	// Default limit if not provided
	if limit <= 0 {
		limit = 10
	}

	return s.Store.ListOrders(ctx, customerID, limit, offset)
}

func isValidTransition(current, next string) bool {
	allowedTransitions := map[string][]string{
		"pending":   {"confirmed", "cancelled"},
		"confirmed": {"shipped", "cancelled"},
		"shipped":   {"delivered"},
		"delivered": {},
		"cancelled": {},
	}

	allowed := allowedTransitions[current]
	for _, status := range allowed {
		if status == next {
			return true
		}
	}
	return false
}
