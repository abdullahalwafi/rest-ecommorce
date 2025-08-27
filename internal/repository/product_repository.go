package repository

import (
	"context"
	"myapp/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProductRepository interface {
	Insert(ctx context.Context, p *model.Product) error
	List(ctx context.Context) ([]model.Product, error)
}

type productRepository struct {
	col *mongo.Collection
}

func NewProductRepository(db *mongo.Database) ProductRepository {
	return &productRepository{col: db.Collection("products")}
}

func (r *productRepository) Insert(ctx context.Context, p *model.Product) error {
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, p)
	return err
}

func (r *productRepository) List(ctx context.Context) ([]model.Product, error) {
	cur, err := r.col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []model.Product
	for cur.Next(ctx) {
		var p model.Product
		if err := cur.Decode(&p); err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}
