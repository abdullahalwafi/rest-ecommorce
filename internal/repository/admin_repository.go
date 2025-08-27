package repository

import (
	"context"
	"myapp/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AdminRepository interface {
	Insert(ctx context.Context, a *model.Admin) error
	FindByEmail(ctx context.Context, email string) (*model.Admin, error)
	Count(ctx context.Context, filter interface{}) (int64, error)
}

type adminRepository struct {
	col *mongo.Collection
}

func NewAdminRepository(db *mongo.Database) AdminRepository {
	return &adminRepository{col: db.Collection("admins")}
}

func (r *adminRepository) Insert(ctx context.Context, a *model.Admin) error {
	a.CreatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, a)
	return err
}

func (r *adminRepository) FindByEmail(ctx context.Context, email string) (*model.Admin, error) {
	var a model.Admin
	err := r.col.FindOne(ctx, bson.M{"email": email}).Decode(&a)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *adminRepository) Count(ctx context.Context, filter interface{}) (int64, error) {
	return r.col.CountDocuments(ctx, filter)
}
