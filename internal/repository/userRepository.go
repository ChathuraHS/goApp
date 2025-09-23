package repository

import (
	"errors"
	"log"
	"unistay/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository interface {
	CreateUser(u domain.User) (domain.User, error)
	GetUserByEmail(email string) (domain.User, error)
	GetUserByID(id uint) (domain.User, error)
	UpdateUser(id uint, u domain.User) (domain.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r userRepository) CreateUser(u domain.User) (domain.User, error) {

	err := r.db.Create(&u).Error
	if err != nil {
		log.Printf("Error creating user: %v", err)
		return domain.User{}, errors.New("failed to create user")
	}

	return u, nil
}

func (r userRepository) GetUserByEmail(email string) (domain.User, error) {

	var user domain.User

	err := r.db.First(&user, "email = ?", email).Error
	if err != nil {
		log.Printf("Error fetching user by email: %v", err)
		return domain.User{}, errors.New("user not found")
	}

	return user, nil
}

func (r userRepository) GetUserByID(id uint) (domain.User, error) {

	var user domain.User

	err := r.db.First(&user, id).Error
	if err != nil {
		log.Printf("Error fetching user by id: %v", err)
		return domain.User{}, errors.New("user not found")
	}

	return user, nil
}

func (r userRepository) UpdateUser(id uint, u domain.User) (domain.User, error) {

	var user domain.User

	err := r.db.Model(&user).Clauses(clause.Returning{}).Where("id = ?", id).Updates(u).Error //Clauses(clause.Returning{}) is used to return the updated record
	if err != nil {                                                                           //Model(&user) is used to specify the model to be updated
		log.Printf("Error updating user: %v", err)
		return domain.User{}, errors.New("failed to update user")
	}

	return user, nil
}
