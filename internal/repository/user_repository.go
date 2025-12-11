// internal/repository/user_repository.go
package repository

import (
	"github.com/anupamavm/GoLangOps/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
    return &UserRepository{db: db}
}

// GetByEmail retrieves user by email
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
    var user models.User
    if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
        return nil, err
    }
    return &user, nil
}

// Create creates a new user
func (r *UserRepository) Create(user *models.User) error {
    return r.db.Create(user).Error
}