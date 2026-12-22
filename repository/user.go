package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"tripneedii-api-backend/model/entity"
	"tripneedii-api-backend/model/query"
)

type userRepository struct{}

type UserRepository interface {
	FindUserByEmail(ctx context.Context, email string) (*entity.User, error)
	CreateUser(ctx context.Context, user *entity.User) error
	GetDefaultTravelStyleID(ctx context.Context) (int32, error)
}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) FindUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	return query.User.WithContext(ctx).
		Where(query.User.Email.Eq(email)).
		First()
}

func (r *userRepository) CreateUser(ctx context.Context, user *entity.User) error {
	return query.User.WithContext(ctx).Create(user)
}

func (r *userRepository) GetDefaultTravelStyleID(ctx context.Context) (int32, error) {
	travelStyle, err := query.TravelStyle.WithContext(ctx).
		Order(query.TravelStyle.ID).
		First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, errors.New("no travel styles are configured")
	}
	if err != nil {
		return 0, err
	}
	return travelStyle.ID, nil
}
