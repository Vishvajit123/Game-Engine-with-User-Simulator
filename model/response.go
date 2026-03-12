package model

type UserResponse struct{
	UserID int `json:"user_id"`
	Correct bool `json:"correct"`
}