package query

import (
	"99team-user-service/internal/domain/model"
	"99team-user-service/internal/domain/repositories"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type queryUser struct {
	db *gorm.DB
}

func NewQuery(db *gorm.DB) repositories.UserRepository {
	return &queryUser{db: db}
}

func (q *queryUser) Create(ctx context.Context, user *model.Users) error {
	return q.db.WithContext(ctx).Create(user).Error
}

func (q *queryUser) FindById(ctx context.Context, id int64) (*model.Users, error) {
	var user model.Users
	if err := q.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("Error occurred while finding user with id %d, error: %w", id, err)
	}
	return &user, nil
}

func (q *queryUser) FindByIds(ctx context.Context, ids []int64) ([]*model.Users, error) {
	var users []*model.Users
	if err := q.db.WithContext(ctx).Where("id IN ?", ids).Find(&users).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("Error occurred while finding user with id %d, error: %w", ids, err)
	}
	return users, nil
}

func (q *queryUser) FindAll(ctx context.Context, page int, pageSize int) ([]*model.Users, error) {
	var users []*model.Users

	offset := (page - 1) * pageSize

	if err := q.db.WithContext(ctx).Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&users).
		Error; err != nil {
		return nil, fmt.Errorf("Error occurred while finding all users, error: %w", err)
	}
	return users, nil
}
