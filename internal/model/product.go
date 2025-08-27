package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Product struct {
	ID         primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	Nama       string              `bson:"nama" json:"nama"`
	Slug       string              `bson:"slug" json:"slug"`
	Deskripsi  string              `bson:"deskripsi" json:"deskripsi"`
	Harga      float64             `bson:"harga" json:"harga"`
	Qty        int                 `bson:"qty" json:"qty"`
	KategoriID *primitive.ObjectID `bson:"kategori_id,omitempty" json:"kategori_id,omitempty"`
	CreatedAt  time.Time           `bson:"createdAt" json:"createdAt"`
	UpdatedAt  time.Time           `bson:"updatedAt" json:"updatedAt"`
}
