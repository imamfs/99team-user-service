package api

type UserData struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type UserListResponse struct {
	Result bool       `json:"result"`
	Users  []UserData `json:"users"`
}

type UserResponse struct {
	Result bool     `json:"result"`
	User   UserData `json:"user"`
}
