package repo

import (
	"errors"
	"todo/db"
	"todo/helpers"
	"todo/src/models"
)

type UserRepo struct{}

func (u UserRepo) GetUsers() []db.UserTable {

	var users []db.UserTable

	for _, v := range db.Users {
		users = append(users, v)
	}

	return users
}

func (u UserRepo) MyAccount() (db.UserTable, error) {

	for _,v := range db.Users {
		if v.Id == helpers.Token.Id {
			return v, nil
		}
	}

	return db.UserTable{}, errors.New("Xatolik!")

}

func (u UserRepo) UserLogin(loginUser models.CreateUser) error {

	var err error
	check := false 
	
	for _, v := range db.Users {
		if v.Password == loginUser.Password && v.Gmail == loginUser.Gmail {
			var authInfo = helpers.AuthorizedUserInfo{
				Id:    v.Id,
				Gmail: loginUser.Gmail,
			}

			check = true

			helpers.Token = &authInfo
			break
		}
	}

	if check == false {
		err = errors.New("Gmail yoki Parol xato! Qaytadan urunib ko'ring!")
	} else {
		return  nil
	}

	return err
}