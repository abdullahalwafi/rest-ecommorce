package utils

import (
    "context"
    "fmt"
    "time"

    "myapp/internal/model"
    "myapp/internal/repository"
)

func SeedAdminIfNotExist(ctx context.Context, adminRepo repository.AdminRepository) error {
    admin, err := adminRepo.FindByEmail(ctx, "admin@example.com")
    if err == nil && admin != nil {
        fmt.Println("Default admin already exists")
        return nil
    }

    hashed, err := HashPassword("password123")
    if err != nil {
        return err
    }

    defaultAdmin := model.Admin{
        Email:     "admin@example.com",
        Password:  hashed,
        Nama:      "Super Admin",
        NoHP:      "0800000000",
        Alamat:    "System",
        Role:      "superadmin",
        CreatedAt: time.Now(),
    }

    err = adminRepo.Insert(ctx, &defaultAdmin)
    if err != nil {
        return err
    }

    fmt.Println("Default admin created: email=admin@example.com, password=password123")
    return nil
}
