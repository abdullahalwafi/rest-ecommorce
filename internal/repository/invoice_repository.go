package repository

import (
	"context"
	"myapp/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type InvoiceRepository interface {
	Create(ctx context.Context, i *model.Invoice) (*model.Invoice, error)
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*model.Invoice, error)
	FindByMemberID(ctx context.Context, memberID primitive.ObjectID) ([]*model.Invoice, error)
	FindByOrderID(ctx context.Context, orderID primitive.ObjectID) (*model.Invoice, error)
}

type invoiceRepository struct {
	col *mongo.Collection
}

func NewInvoiceRepository(db *mongo.Database) InvoiceRepository {
	return &invoiceRepository{col: db.Collection("invoices")}
}

func (r *invoiceRepository) Create(ctx context.Context, i *model.Invoice) (*model.Invoice, error) {
	i.CreatedAt = time.Now()
	i.UpdatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, i)
	if err != nil {
		return nil, err
	}
	return i, nil
}

func (r *invoiceRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) error {
	_, err := r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"status": status, "updatedat": time.Now()}})
	return err
}

func (r *invoiceRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Invoice, error) {
	var i model.Invoice
	if err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&i); err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *invoiceRepository) FindByMemberID(ctx context.Context, memberID primitive.ObjectID) ([]*model.Invoice, error) {
	cur, err := r.col.Find(ctx, bson.M{"memberid": memberID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var invoices []*model.Invoice
	for cur.Next(ctx) {
		var i model.Invoice
		if err := cur.Decode(&i); err != nil {
			return nil, err
		}
		invoices = append(invoices, &i)
	}
	return invoices, nil
}

func (r *invoiceRepository) FindByOrderID(ctx context.Context, orderID primitive.ObjectID) (*model.Invoice, error) {
	var i model.Invoice
	if err := r.col.FindOne(ctx, bson.M{"orderid": orderID}).Decode(&i); err != nil {
		return nil, err
	}
	return &i, nil
}
