package usecase

import (
	"context"
	"myapp/internal/model"
	"myapp/internal/repository"
	"time"
)

type ProductUsecase interface {
	Create(ctx context.Context, in CreateProductInput) (string, error)
	List(ctx context.Context) ([]model.Product, error)
}

type CreateProductInput struct {
	Nama      string
	Slug      string
	Deskripsi string
	Harga     float64
	Qty       int
}

type productUsecase struct {
	productRepo repository.ProductRepository
}

func NewProductUsecase(p repository.ProductRepository) ProductUsecase {
	return &productUsecase{productRepo: p}
}

func (u *productUsecase) Create(ctx context.Context, in CreateProductInput) (string, error) {
	p := &model.Product{
		Nama:      in.Nama,
		Slug:      in.Slug,
		Deskripsi: in.Deskripsi,
		Harga:     in.Harga,
		Qty:       in.Qty,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := u.productRepo.Insert(ctx, p); err != nil {
		return "", err
	}
	return p.ID.Hex(), nil
}

func (u *productUsecase) List(ctx context.Context) ([]model.Product, error) {
	return u.productRepo.List(ctx)
}
