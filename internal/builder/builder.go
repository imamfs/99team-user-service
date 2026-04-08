package builder

import (
	"99team-user-service/internal/api"
	"99team-user-service/internal/domain/entities"
	"99team-user-service/internal/domain/model"
)

func NewUserBuilderResponse(result bool, user model.Users) api.UserResponse {
	var userData api.UserData

	if result {
		userData = api.UserData{
			ID:        user.ID,
			Name:      user.Name,
			CreatedAt: user.CreatedAt.UnixMicro(),
			UpdatedAt: user.UpdatedAt.UnixMicro(),
		}
	} else {
		userData = api.UserData{}
	}

	return api.UserResponse{Result: result, User: userData}
}

func NewUserListBuilderResponse(result bool, users []*model.Users) api.UserListResponse {
	var userList []api.UserData

	if result {
		for _, user := range users {
			userList = append(userList, api.UserData{
				ID:        user.ID,
				Name:      user.Name,
				CreatedAt: user.CreatedAt.UnixMicro(),
				UpdatedAt: user.UpdatedAt.UnixMicro(),
			})
		}
	} else {
		userList = []api.UserData{}
	}

	return api.UserListResponse{Result: result, Users: userList}
}

func ModelBuilder(userParams entities.User) model.Users {
	return model.Users{
		Name:      userParams.Name,
		CreatedAt: userParams.CreatedAt,
		UpdatedAt: userParams.UpdatedAt,
	}
}
