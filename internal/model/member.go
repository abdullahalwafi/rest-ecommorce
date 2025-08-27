package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Member struct {
	ID          primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	Nama        string              `bson:"nama" json:"nama"`
	Email       string              `bson:"email" json:"email"`
	NoHP        string              `bson:"nohp,omitempty" json:"nohp,omitempty"`
	Password    string              `bson:"password" json:"-"`
	Alamat      string              `bson:"alamat,omitempty" json:"alamat,omitempty"`
	RecruiterID *primitive.ObjectID `bson:"recruiterId,omitempty" json:"recruiterId,omitempty"`
	Status      string              `bson:"status" json:"status"`
	CreatedAt   time.Time           `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time           `bson:"updatedAt" json:"updatedAt"`
}
