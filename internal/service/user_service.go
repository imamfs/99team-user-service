package service

import (
	"99team-user-service/internal/api"
	"99team-user-service/internal/builder"
	"99team-user-service/internal/domain/entities"
	"99team-user-service/internal/domain/model"
	"99team-user-service/internal/domain/repositories"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

type UserService interface {
	Create(ctx context.Context, name string) (api.UserResponse, int)
	GetById(ctx context.Context, id string) (api.UserResponse, int)
	GetByIds(ctx context.Context, ids []int64) (api.UserListResponse, int)
	GetAll(ctx context.Context, page string, pageSize string) (api.UserListResponse, int)
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) Create(ctx context.Context, name string) (api.UserResponse, int) {
	// Validate username
	userParam, err := entities.NewUser(name)
	if err != nil {
		fmt.Print(err)
		return builder.NewUserBuilderResponse(false, model.Users{}), http.StatusBadRequest
	}

	// Convert user param to user model
	user := builder.ModelBuilder(userParam)

	// Save new user
	if err := s.userRepo.Create(ctx, &user); err != nil {
		fmt.Print(err)
		return builder.NewUserBuilderResponse(false, model.Users{}), http.StatusInternalServerError
	}

	return builder.NewUserBuilderResponse(true, user), http.StatusOK
}

func (s *userService) GetById(ctx context.Context, id string) (api.UserResponse, int) {
	// Convert id string to int
	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Print(err)
		return builder.NewUserBuilderResponse(false, model.Users{}), http.StatusBadRequest
	}

	// Validate id
	if idInt <= 0 {
		return builder.NewUserBuilderResponse(false, model.Users{}), http.StatusBadRequest
	}

	// Find user by id
	user, err := s.userRepo.FindById(ctx, int64(idInt))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Print(err)
			return builder.NewUserBuilderResponse(false, model.Users{}), http.StatusNotFound
		}
		fmt.Print(err)
		return builder.NewUserBuilderResponse(false, model.Users{}), http.StatusInternalServerError
	}

	return builder.NewUserBuilderResponse(true, *user), http.StatusOK
}

func (s *userService) GetByIds(ctx context.Context, ids []int64) (api.UserListResponse, int) {
	// Check if param ids exist
	if len(ids) == 0 {
		fmt.Print("No ids provided")
		return builder.NewUserListBuilderResponse(false, nil), http.StatusBadRequest
	}

	// Find user by list of ids
	user, err := s.userRepo.FindByIds(ctx, ids)
	if err != nil {
		fmt.Print(err)
		return builder.NewUserListBuilderResponse(false, nil), http.StatusInternalServerError
	}

	return builder.NewUserListBuilderResponse(true, user), http.StatusOK
}

func (s *userService) GetAll(ctx context.Context, page string, pageSize string) (api.UserListResponse, int) {
	// Convert page and page size string to integer
	pageInt, err := strconv.Atoi(page)
	if err != nil {
		fmt.Print(err)
		return builder.NewUserListBuilderResponse(false, nil), http.StatusBadRequest
	}

	pageSizeInt, err := strconv.Atoi(pageSize)
	if err != nil {
		fmt.Print(err)
		return builder.NewUserListBuilderResponse(false, nil), http.StatusBadRequest
	}

	// Validate page and page size
	if pageInt <= 0 || pageSizeInt <= 0 {
		return builder.NewUserListBuilderResponse(false, nil), http.StatusBadRequest
	}

	// Find all user paginated by page and page size
	users, err := s.userRepo.FindAll(ctx, pageInt, pageSizeInt)
	if err != nil {
		fmt.Print(err)
		return builder.NewUserListBuilderResponse(false, nil), http.StatusInternalServerError
	}

	return builder.NewUserListBuilderResponse(true, users), http.StatusOK
}
