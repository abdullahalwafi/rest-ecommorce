package usecase

import (
	"context"
	"errors"
	"myapp/internal/model"
	"myapp/internal/repository"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type InvoiceUsecase interface {
	CreateInvoice(ctx context.Context, in CreateInvoiceInput) (*model.Invoice, error)
	GetByID(ctx context.Context, idHex string) (*model.Invoice, error)
	GetByMemberID(ctx context.Context, memberIDHex string) ([]*model.Invoice, error)
	GetByOrderID(ctx context.Context, orderIDHex string) (*model.Invoice, error)
}

type CreateInvoiceInput struct {
	OrderID       string
	MemberID      string
	Status        string
	PaymentStatus string
	Amount        float64
}

type invoiceUsecase struct {
	repo repository.InvoiceRepository
}

func NewInvoiceUsecase(repo repository.InvoiceRepository) InvoiceUsecase {
	return &invoiceUsecase{repo: repo}
}

func (u *invoiceUsecase) CreateInvoice(ctx context.Context, in CreateInvoiceInput) (*model.Invoice, error) {
	orderID, err := primitive.ObjectIDFromHex(in.OrderID)
	if err != nil {
		return nil, errors.New("invalid order id")
	}
	memberID, err := primitive.ObjectIDFromHex(in.MemberID)
	if err != nil {
		return nil, errors.New("invalid member id")
	}

	invoice := &model.Invoice{
		OrderID:       orderID,
		MemberID:      memberID,
		Amount:        in.Amount,
		Status:        in.Status,
		PaymentStatus: in.PaymentStatus,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	inv, err := u.repo.Create(ctx, invoice) 
	if err != nil {
		return nil, err
	}
	return inv, nil
}


func (u *invoiceUsecase) GetByID(ctx context.Context, idHex string) (*model.Invoice, error) {
	id, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		return nil, err
	}
	return u.repo.FindByID(ctx, id)
}

func (u *invoiceUsecase) GetByMemberID(ctx context.Context, memberIDHex string) ([]*model.Invoice, error) {
	memberID, err := primitive.ObjectIDFromHex(memberIDHex)
	if err != nil {
		return nil, err
	}
	return u.repo.FindByMemberID(ctx, memberID)
}

func (u *invoiceUsecase) GetByOrderID(ctx context.Context, orderIDHex string) (*model.Invoice, error) {
	orderID, err := primitive.ObjectIDFromHex(orderIDHex)
	if err != nil {
		return nil, err
	}
	return u.repo.FindByOrderID(ctx, orderID)
}
