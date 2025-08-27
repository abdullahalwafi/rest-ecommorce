package repository

import (
	"context"
	"myapp/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type OrderRepository interface {
	Create(ctx context.Context, o *model.Order) (*model.Order, error)
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*model.Order, error)
}

type orderRepository struct {
	col *mongo.Collection
}

func NewOrderRepository(db *mongo.Database) OrderRepository {
	return &orderRepository{col: db.Collection("orders")}
}

func (r *orderRepository) Create(ctx context.Context, o *model.Order) (*model.Order, error) {
	o.CreatedAt = time.Now()
	o.UpdatedAt = time.Now()

	res, err := r.col.InsertOne(ctx, o)
	if err != nil {
		return nil, err
	}

	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		o.ID = oid
	}

	return o, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) error {
	_, err := r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"status": status, "updatedat": time.Now()}})
	return err
}

func (r *orderRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Order, error) {
	var o model.Order
	if err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&o); err != nil {
		return nil, err
	}
	return &o, nil
}
