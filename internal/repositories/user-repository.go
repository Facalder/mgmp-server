package repositories

import (
	"database/sql"
	"errors"
	"mgmp-server/internal/entities"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *entities.User) error
	Get(limit, offset int) ([]entities.User, error)
	Update(user *entities.User) error
	Delete(publicId string) error

	FindById(publicId string) (*entities.User, error)
	FindByEmail(email string) (*entities.User, error)

	EmailExists(email string) (bool, error)
}

type userRepository struct {
	db *gorm.DB
}

// Create implements [UserRepository].
func (u *userRepository) Create(user *entities.User) error {
	return u.db.Create(user).Error
}

// Delete implements [UserRepository].
func (u *userRepository) Delete(publicId string) error {
	return u.db.Delete(&entities.User{}, "public_id = ?", publicId).Error
}

// EmailExists implements [UserRepository].
func (u *userRepository) EmailExists(email string) (bool, error) {
	_, err := u.FindByEmail(email)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}

		return false, nil
	}

	return true, nil
}

// FindByEmail implements [UserRepository].
func (u *userRepository) FindByEmail(email string) (*entities.User, error) {
	var user entities.User

	err := u.db.Where("email = ?", email).First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// FindById implements [UserRepository].
func (u *userRepository) FindById(publicId string) (*entities.User, error) {
	var user entities.User

	err := u.db.Where("public_id = ?", publicId).First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Get implements [UserRepository].
func (u *userRepository) Get(limit int, offset int) ([]entities.User, error) {
	var users []entities.User

	query := u.db.Model(&entities.User{})

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(limit)
	}

	err := query.Find(&users).Error

	return users, err
}

// Update implements [UserRepository].
func (u *userRepository) Update(user *entities.User) error {
	return u.db.Save(user).Error
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}
