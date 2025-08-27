package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Order struct {
	ID         primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	MemberID   primitive.ObjectID   `bson:"member_id" json:"member_id"`
	Products   []OrderItem          `bson:"products" json:"products"`
	TotalPrice float64              `bson:"total_price" json:"total_price"`
	Status     string               `bson:"status" json:"status"` // pending, paid, cancelled
	CreatedAt  time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time            `bson:"updated_at" json:"updated_at"`
}

type OrderItem struct {
	ProductID primitive.ObjectID `bson:"product_id" json:"product_id"`
	Quantity  int                `bson:"quantity" json:"quantity"`
	Price     float64            `bson:"price" json:"price"`
}
