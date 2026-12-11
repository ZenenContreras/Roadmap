package services

import (
	"context"
	"errors"
	"git2post/internal/models"
)

type UserRepository interface {
	GetAll(ctx context.Context) ([]models.Users, error)
	GetById(ctx context.Context, id int) (models.Users, error)
	Create(ctx context.Context, user models.Users) (models.Users, error)
	Delete(ctx context.Context, id int) error
}

type UserService struct {
	repo UserRepository
}

func NewUserService (repo UserRepository) *UserService {
	return &UserService{repo : repo}
}

var ErrUserNotFound = errors.New("user not found")
var ErrInvalidUserId = errors.New("Invalid Id")

func (s *UserService) GetUsers(ctx context.Context) ([]models.Users, error){
	return s.repo.GetAll(ctx)
}

func (s *UserService) GetUser(ctx context.Context, id int) (models.Users, error) {
	if id <= 0 {
		return models.Users{}, ErrInvalidUserId
	}

	return s.repo.GetById(ctx, id)
}

func (s *UserService) CreateUser( ctx context.Context, user models.Users) (models.Users, error) {
	return s.repo.Create(ctx, user)

}

func (s *UserService) DeleteUser (ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}