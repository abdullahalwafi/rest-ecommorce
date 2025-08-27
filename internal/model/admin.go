package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Admin struct {
    ID        primitive.ObjectID `bson:"_id,omitempty"`
    Email     string             `bson:"email"`
    Password  string             `bson:"password"`
    Nama      string             `bson:"nama"`
    NoHP      string             `bson:"no_hp"`
    Alamat    string             `bson:"alamat"`
    Role      string             `bson:"role"`
    CreatedAt time.Time          `bson:"created_at"`
}
