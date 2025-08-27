package main

import (
	"context"
	"log"
	"myapp/internal/delivery/http"
	"myapp/internal/repository"
	"myapp/internal/usecase"
	"myapp/pkg/utils"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment")
	}

	// env
	mongoURI := os.Getenv("MONGO_URI")
	mongoDB := os.Getenv("MONGO_DB")
	jwtSecret := os.Getenv("JWT_SECRET")
	appPort := os.Getenv("APP_PORT")

	if mongoURI == "" || mongoDB == "" || jwtSecret == "" {
		log.Fatal("MONGO_URI, MONGO_DB and JWT_SECRET must be set")
	}
	if appPort == "" {
		appPort = "8080"
	}

	// connect mongo
	client, db, err := utils.ConnectMongo(mongoURI, mongoDB)
	if err != nil {
		log.Fatalf("connect mongo: %v", err)
	}
	_ = client

	// repositories
	memberRepo := repository.NewMemberRepository(db)
	adminRepo := repository.NewAdminRepository(db)
	productRepo := repository.NewProductRepository(db)

	// usecases
	memberUC := usecase.NewMemberUsecase(memberRepo, adminRepo)
	adminUC := usecase.NewAdminUsecase(adminRepo)
	productUC := usecase.NewProductUsecase(productRepo)

	// seed admin
	ctx := context.Background()
	if err := utils.SeedAdminIfNotExist(ctx, adminRepo); err != nil {
		log.Fatal(err)
	}

	// router + handlers
	r := gin.Default()
	h := http.NewHandler(memberUC, adminUC, productUC, jwtSecret)

	// public
	r.POST("/members/register", h.RegisterMember)
	r.POST("/members/login", h.LoginMember)
	r.GET("/products", h.ListProducts)

	// admin
	adminGroup := r.Group("/admin")
	adminGroup.Use(h.BasicAuthMiddleware())
	adminGroup.POST("/create", h.CreateAdmin)
	adminGroup.GET("/login", h.AdminLogin)
	adminGroup.POST("/products", h.CreateProduct)

	// member
	memberGroup := r.Group("/member")
	memberGroup.Use(h.JWTMiddleware())
	memberGroup.GET("/me", h.MemberMe)

	log.Printf("server running on :%s\n", appPort)
	if err := r.Run(":" + appPort); err != nil {
		log.Fatalf("server run: %v", err)
	}
}
