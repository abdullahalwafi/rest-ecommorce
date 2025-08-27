package usecase

import (
	"context"
	"myapp/internal/model"
	"myapp/internal/repository"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderUsecase interface {
	CreateOrder(ctx context.Context, memberID string, items []model.OrderItem) (string, error)
	PayOrder(ctx context.Context, orderID string) error
}

type orderUsecase struct {
	orderRepo   repository.OrderRepository
	invoiceRepo repository.InvoiceRepository
}

func NewOrderUsecase(o repository.OrderRepository, i repository.InvoiceRepository) OrderUsecase {
	return &orderUsecase{orderRepo: o, invoiceRepo: i}
}

func (u *orderUsecase) CreateOrder(ctx context.Context, memberID string, items []model.OrderItem) (string, error) {
	oid, err := primitive.ObjectIDFromHex(memberID)
	if err != nil {
		return "", err
	}

	var total float64
	for _, it := range items {
		total += it.Price * float64(it.Quantity)
	}

	order := &model.Order{
		MemberID:   oid,
		Products:   items,
		TotalPrice: total,
		Status:     "pending",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	oCreated, err := u.orderRepo.Create(ctx, order)
	if err != nil {
		return "", err
	}

	invoice := &model.Invoice{
		OrderID:   oCreated.ID,
		MemberID:  oid,
		Amount:    total,
		Status:    "unpaid",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = u.invoiceRepo.Create(ctx, invoice)
	if err != nil {
		return "", err
	}

	return oCreated.ID.Hex(), nil
}

func (u *orderUsecase) PayOrder(ctx context.Context, orderID string) error {
	oid, err := primitive.ObjectIDFromHex(orderID)
	if err != nil {
		return err
	}

	if err := u.orderRepo.UpdateStatus(ctx, oid, "paid"); err != nil {
		return err
	}

	inv, err := u.invoiceRepo.FindByOrderID(ctx, oid)
	if err != nil {
		return err
	}

	return u.invoiceRepo.UpdateStatus(ctx, inv.ID, "paid")
}
