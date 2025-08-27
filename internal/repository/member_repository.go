package repository

import (
	"context"
	"myapp/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MemberRepository interface {
	Insert(ctx context.Context, m *model.Member) error
	FindByEmail(ctx context.Context, email string) (*model.Member, error)
	FindByID(ctx context.Context, id interface{}) (*model.Member, error)
}

type memberRepository struct {
	col *mongo.Collection
}

func NewMemberRepository(db *mongo.Database) MemberRepository {
	return &memberRepository{col: db.Collection("members")}
}

func (r *memberRepository) Insert(ctx context.Context, m *model.Member) error {
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, m)
	return err
}

func (r *memberRepository) FindByEmail(ctx context.Context, email string) (*model.Member, error) {
	var m model.Member
	err := r.col.FindOne(ctx, bson.M{"email": email}).Decode(&m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *memberRepository) FindByID(ctx context.Context, id interface{}) (*model.Member, error) {
	var m model.Member
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
