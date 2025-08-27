package usecase

import (
	"context"
	"errors"
	"myapp/internal/model"
	"myapp/internal/repository"
	"myapp/pkg/utils"
	"time"
)

type AdminUsecase interface {
	Register(ctx context.Context, email, password string) (*model.Admin, error)
	Login(ctx context.Context, email, password string) (string, error)

	
	CreateAdmin(ctx context.Context, input CreateAdminInput) (*model.Admin, error)
	AuthenticateBasic(ctx context.Context, email, password string) (*model.Admin, error)
}

type adminUsecase struct {
	adminRepo repository.AdminRepository
}


type CreateAdminInput struct {
    Email    string
    Password string
    Nama     string
    NoHP     string
    Alamat   string
    Role     string
}

func NewAdminUsecase(adminRepo repository.AdminRepository) AdminUsecase {
	return &adminUsecase{adminRepo: adminRepo}
}

func (uc *adminUsecase) Register(ctx context.Context, email, password string) (*model.Admin, error) {
	_, err := uc.adminRepo.FindByEmail(ctx, email)
	if err == nil {
		return nil, errors.New("email already exists")
	}

	hashed, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	admin := model.Admin{
		Email:     email,
		Password:  hashed,
		CreatedAt: time.Now(),
	}

	err = uc.adminRepo.Insert(ctx, &admin)
	if err != nil {
		return nil, err
	}

	return &admin, nil
}

func (uc *adminUsecase) Login(ctx context.Context, email, password string) (string, error) {
	admin, err := uc.adminRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if !utils.CheckPassword(password, admin.Password) {
		return "", errors.New("invalid credentials")
	}

	token, err := utils.GenerateJWT(admin.Email)
	if err != nil {
		return "", err
	}

	return token, nil
}


func (uc *adminUsecase) CreateAdmin(ctx context.Context, input CreateAdminInput) (*model.Admin, error) {
	return uc.Register(ctx, input.Email, input.Password)
}

func (uc *adminUsecase) AuthenticateBasic(ctx context.Context, email, password string) (*model.Admin, error) {
	admin, err := uc.adminRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !utils.CheckPassword(password, admin.Password) {
		return nil, errors.New("invalid credentials")
	}

	return admin, nil
}
