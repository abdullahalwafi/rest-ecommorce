package usecase

import (
	"context"
	"errors"
	"myapp/internal/model"
	"myapp/internal/repository"
	"myapp/pkg/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MemberUsecase interface {
	Register(ctx context.Context, in RegisterInput) (string, error)
	Login(ctx context.Context, in LoginInput) (string, error)
	GetByID(ctx context.Context, idHex string) (*model.Member, error)
}

type RegisterInput struct {
	Nama        string
	Email       string
	NoHP        string
	Password    string
	Alamat      string
	RecruiterID string
}

type LoginInput struct {
	Email    string
	Password string
}

type memberUsecase struct {
	memberRepo repository.MemberRepository
	adminRepo  repository.AdminRepository
}

func NewMemberUsecase(m repository.MemberRepository, a repository.AdminRepository) MemberUsecase {
	return &memberUsecase{memberRepo: m, adminRepo: a}
}

func (u *memberUsecase) Register(ctx context.Context, in RegisterInput) (string, error) {
	_, err := u.memberRepo.FindByEmail(ctx, in.Email)
	if err == nil {
		return "", errors.New("email already used")
	}
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return "", err
	}

	hashed, err := utils.HashPassword(in.Password)
	if err != nil {
		return "", err
	}

	var recID *primitive.ObjectID
	if in.RecruiterID != "" {
		if oid, e := primitive.ObjectIDFromHex(in.RecruiterID); e == nil {
			recID = &oid
		}
	}

	member := &model.Member{
		Nama:        in.Nama,
		Email:       in.Email,
		NoHP:        in.NoHP,
		Password:    hashed,
		Alamat:      in.Alamat,
		RecruiterID: recID,
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := u.memberRepo.Insert(ctx, member); err != nil {
		return "", err
	}
	return member.ID.Hex(), nil
}

func (u *memberUsecase) Login(ctx context.Context, in LoginInput) (string, error) {
	m, err := u.memberRepo.FindByEmail(ctx, in.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if !utils.CheckPassword(m.Password, in.Password) {
		return "", errors.New("invalid credentials")
	}

	token, err := utils.GenerateJWT(m.ID.Hex())
	if err != nil {
		return "", err
	}
	return token, nil
}

func (u *memberUsecase) GetByID(ctx context.Context, idHex string) (*model.Member, error) {
	oid, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		return nil, err
	}
	return u.memberRepo.FindByID(ctx, oid)
}
