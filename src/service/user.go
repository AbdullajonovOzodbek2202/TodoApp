package service

import (
	"todo/db"
	"todo/src/models"
	"todo/src/repo"
)

type UserService struct {
	userRepo repo.UserRepo
}

func (u UserService) GetUsers() ([]db.UserTable) {

	users := u.userRepo.GetUsers()

	return users
}

func (u UserService) MyAccount() (db.UserTable, error) {

	user, err := u.userRepo.MyAccount()

	return user, err
}

func (u UserService) UserLogin(loginUser models.CreateUser) error {

	err := u.userRepo.UserLogin(loginUser)

	return  err

}