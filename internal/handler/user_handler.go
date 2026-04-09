package handler

import (
	"99team-user-service/internal/service"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type userHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *userHandler {
	return &userHandler{userService: userService}
}

func (h *userHandler) Create(ctx *gin.Context) {
	// Get the 'name' query parameter from the request
	name := strings.TrimSpace(ctx.Query("name"))

	// Call the Create method of the user service with the provided name
	service, httpStatus := h.userService.Create(ctx, name)

	// Return the response as JSON with the appropriate HTTP status code
	ctx.JSON(httpStatus, service)
}

func (h *userHandler) GetById(ctx *gin.Context) {
	// Get the 'id' path parameter from the request
	id := ctx.Param("id")

	// Call the GetById method of the user service with the provided id
	service, httpStatus := h.userService.GetById(ctx, id)

	// Return the response as JSON with the appropriate HTTP status code
	ctx.JSON(httpStatus, service)
}

func (h *userHandler) GetByIds(ctx *gin.Context) {
	// Get the 'ids' query parameter from the request, which is expected to be a comma-separated string of IDs
	idsParam := ctx.Query("ids")
	idStr := strings.Split(idsParam, ",")

	// Convert the string IDs to a slice of int64
	var ids []int64
	for _, value := range idStr {
		id, err := strconv.Atoi(value)
		if err != nil {
			continue
		}
		ids = append(ids, int64(id))
	}

	// Call the GetByIds method of the user service with the provided slice of IDs
	service, httpStatus := h.userService.GetByIds(ctx, ids)

	// Return the response as JSON with the appropriate HTTP status code
	ctx.JSON(httpStatus, service)
}

func (h *userHandler) GetAll(ctx *gin.Context) {
	// Get the 'page_num' and 'page_size' query parameters from the request for pagination
	page := ctx.Query("page_num")
	pageSize := ctx.Query("page_size")

	// Call the GetAll method of the user service with the provided pagination parameters
	service, httpStatus := h.userService.GetAll(ctx, page, pageSize)

	// Return the response as JSON with the appropriate HTTP status code
	ctx.JSON(httpStatus, service)
}
