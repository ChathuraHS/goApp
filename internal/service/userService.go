package service

import (
	"errors"
	"unistay/internal/domain"
	"unistay/internal/dto"
	"unistay/internal/helper"
	"unistay/internal/repository"
)

type UserService struct {
	// Add fields for dependencies like database connections, etc.
	Repo repository.UserRepository
	Auth helper.Auth
}

func (s UserService) Signup(input dto.UserSignup) (string, error) {

	hPassword, err := s.Auth.CreateHashedPassword(input.Password)

	if err != nil {
		return "", err
	}

	user, err := s.Repo.CreateUser(domain.User{
		Email:    input.Email,
		Phone:    input.Phone,
		Password: hPassword,
	})

	//generate token
	return s.Auth.GenerateToken(user.ID, user.Email, user.UserType)

}

func (s UserService) findUserByEmail(email string) (*domain.User, error) {
	user, err := s.Repo.GetUserByEmail(email)
	return &user, err
}

func (s UserService) Login(email string, password string) (string, error) {

	user, err := s.findUserByEmail(email)
	if err != nil {
		return "", errors.New("user not found with given email")
	}

	err = s.Auth.VeifyPassword(user.Password, password)
	if err != nil {
		return "", err
	}

	//generate token
	return s.Auth.GenerateToken(user.ID, user.Email, user.UserType)
}

func (s UserService) GetVerificationCode(e domain.User) (int, error) {
	return 0, nil
}

func (s UserService) VerifyCode(id uint, code int) error {
	return nil
}

func (s UserService) CreateProfile(id uint, code int) error {
	return nil
}

func (s UserService) GetProfile(id uint) (*domain.User, error) {
	return nil, nil
}

func (s UserService) UpdateProfile(id uint, input any) error {
	return nil
}

func (s UserService) BecomeRenter(id uint, input any) (string, error) {
	return "", nil
}

func (s UserService) GetPendingBooking(userID uint) ([]interface{}, error) {
	return nil, nil
}

func (s UserService) AddPendingBooking(bookingDetails any, u domain.User) ([]interface{}, error) {
	return nil, nil
}

func (s UserService) CreateBooking(u domain.User) (int, error) {
	return 0, nil
}

func (s UserService) GetBookings(u domain.User) ([]interface{}, error) {
	return nil, nil
}

func (s UserService) GetBookingByID(bookingID uint, uId uint) ([]interface{}, error) {
	return nil, nil
}
