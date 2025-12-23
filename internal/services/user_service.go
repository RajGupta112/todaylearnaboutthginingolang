package services

import "ginmastery/internal/models"

var users = []models.User{
	{ID: 1, Name: "Raj", Email: "raj@example.com"},
}

func GetAllUsers() []models.User {
	return users
}

func CreateUser(user models.User) models.User {
	user.ID = len(users) + 1
	users = append(users, user)
	return user
}
