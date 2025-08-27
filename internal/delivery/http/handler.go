package http

import (
	"context"
	"encoding/base64"
	"net/http"
	"myapp/internal/usecase"
	"myapp/pkg/utils"
	"strings"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	memberUC usecase.MemberUsecase
	adminUC  usecase.AdminUsecase
	productUC usecase.ProductUsecase
	jwtSecret string
}

func NewHandler(m usecase.MemberUsecase, a usecase.AdminUsecase, p usecase.ProductUsecase, jwtSecret string) *Handler {
	return &Handler{
		memberUC: m,
		adminUC: a,
		productUC: p,
		jwtSecret: jwtSecret,
	}
}

// RegisterMember POST /members/register
func (h *Handler) RegisterMember(c *gin.Context) {
	var req struct {
		Nama        string `json:"nama" binding:"required"`
		Email       string `json:"email" binding:"required"`
		NoHP        string `json:"nohp"`
		Password    string `json:"password" binding:"required"`
		Alamat      string `json:"alamat"`
		RecruiterID string `json:"recruiterId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.memberUC.Register(c.Request.Context(), usecase.RegisterInput{
		Nama: req.Nama, Email: req.Email, NoHP: req.NoHP, Password: req.Password, Alamat: req.Alamat, RecruiterID: req.RecruiterID,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// LoginMember POST /members/login
func (h *Handler) LoginMember(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := h.memberUC.Login(c.Request.Context(), usecase.LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// CreateAdmin POST /admin/create (protected by Basic)
func (h *Handler) CreateAdmin(c *gin.Context) {
	var req struct {
		Nama     string `json:"nama" binding:"required"`
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		NoHP     string `json:"nohp"`
		Alamat   string `json:"alamat"`
		Role     string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.adminUC.CreateAdmin(c.Request.Context(), usecase.CreateAdminInput{
		Nama: req.Nama, Email: req.Email, Password: req.Password, NoHP: req.NoHP, Alamat: req.Alamat, Role: req.Role,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// AdminLogin GET /admin/login (only reachable if Basic auth succeeded)
func (h *Handler) AdminLogin(c *gin.Context) {
	// basic auth middleware sets "admin" in context
	admin := c.GetString("admin_email")
	c.JSON(http.StatusOK, gin.H{"message": "admin authenticated", "admin": admin})
}

// CreateProduct POST /admin/products (admin basic auth)
func (h *Handler) CreateProduct(c *gin.Context) {
	var req struct {
		Nama      string  `json:"nama" binding:"required"`
		Slug      string  `json:"slug" binding:"required"`
		Deskripsi string  `json:"deskripsi"`
		Harga     float64 `json:"harga"`
		Qty       int     `json:"qty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.productUC.Create(c.Request.Context(), usecase.CreateProductInput{
		Nama: req.Nama, Slug: req.Slug, Deskripsi: req.Deskripsi, Harga: req.Harga, Qty: req.Qty,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// ListProducts GET /products
func (h *Handler) ListProducts(c *gin.Context) {
	list, err := h.productUC.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// MemberMe GET /member/me (JWT protected)
func (h *Handler) MemberMe(c *gin.Context) {
	memberId := c.GetString("member_id")
	if memberId == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no member in context"})
		return
	}
	m, err := h.memberUC.GetByID(c.Request.Context(), memberId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// hide password
	m.Password = ""
	c.JSON(http.StatusOK, m)
}

/* ---------------- Middleware injection as methods ---------------- */

// BasicAuthMiddleware validates Authorization header Basic and sets admin_email in context
func (h *Handler) BasicAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.Header("WWW-Authenticate", `Basic realm="Restricted"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "basic" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			return
		}
		payload, err := base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid base64"})
			return
		}
		pair := strings.SplitN(string(payload), ":", 2)
		if len(pair) != 2 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid basic auth format"})
			return
		}
		email := pair[0]
		password := pair[1]
		admin, err := h.adminUC.AuthenticateBasic(context.Background(), email, password)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		// set admin email to context for handlers
		c.Set("admin_email", admin.Email)
		c.Next()
	}
}

// JWTMiddleware validates Bearer token and sets member_id in context
func (h *Handler) JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			return
		}
		token := parts[1]
		sub, err := utils.ParseJWT(token, h.jwtSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		// set member id
		c.Set("member_id", sub)
		c.Next()
	}
}
