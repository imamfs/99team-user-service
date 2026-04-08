package repositories

import (
	"99team-user-service/internal/domain/model"
	"context"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.Users) error
	FindById(ctx context.Context, id int64) (*model.Users, error)
	FindByIds(ctx context.Context, ids []int64) ([]*model.Users, error)
	FindAll(ctx context.Context, page int, pageSize int) ([]*model.Users, error)
}
