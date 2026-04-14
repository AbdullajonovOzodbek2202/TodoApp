package handlers

import (
	"fmt"
	"todo/cache"
	"todo/db"
	"todo/helpers"
	"todo/src/models"
)

func (h Handler) SignUp() {
	var newUser models.CreateUser

	for {
		helpers.ClearTerminal()
		var gmail string
		var exists bool
		fmt.Print("\033[32mGmailingizni kiriting:\033[0m ")
		fmt.Scanln(&gmail)
		helpers.ClearTerminal()

		for _, v := range db.Users {
			if v.Gmail == newUser.Gmail {
				exists = true
				fmt.Println("\033[31mBU Gamil oldin ro'yxatdan o'tgan: Qayta urunib ko'ring!\033[0m")
				break
			}
		}

		if !exists {
			newUser.Gmail = gmail
			break
		}

	}

	for {
		var firstCreating string
		var secondCreating string

		fmt.Print("\033[32mParol yarating:\033[0m ")
		fmt.Scanln(&firstCreating)

		err := helpers.CheckPassword(firstCreating)

		if err != nil {
			fmt.Println(err)
			continue
		}

		fmt.Print("\033[32mParolni qayta kiriting:\033[0m ")
		fmt.Scanln(&secondCreating)
		helpers.ClearTerminal()

		if firstCreating == secondCreating {
			newUser.Password = firstCreating
			break
		}
		helpers.ClearTerminal()

		fmt.Println("\033[31mParollar o'zaro mos emas qayta harakat qilib ko'ring!\033[0m")

	}

	otp := helpers.GenOTP()

	cache.Cache[newUser.Gmail] = cache.CacheData{
		OtpCode: otp,
		NewUser: newUser,
	}

	helpers.SendOtpToGmail(otp, newUser.Gmail)

	var enteredCode string
	var newUserGmail string

	fmt.Print("Enter your gmail: ")
	fmt.Scanln(&newUserGmail)

	fmt.Print("We send otpcode to your gmail! Enter it here: ")
	fmt.Scanln(&enteredCode)

	helpers.ClearTerminal()

	value, ok := cache.Cache[newUserGmail]
	if !ok {
		fmt.Println("\033[31mOTP code error!\033[0m")
		return
	}

	if value.OtpCode != enteredCode {
		fmt.Println("\033[31mOTP code error!\033[0m")
	}

	newRegUser := db.UserTable{Id: uint64(len(db.Users) + 1), Gmail: value.NewUser.Gmail, Password: value.NewUser.Password}

	db.Users = append(db.Users, newRegUser)

	delete(cache.Cache, newUserGmail)
	helpers.ClearTerminal()

	var authInfo helpers.AuthorizedUserInfo = helpers.AuthorizedUserInfo{
		Id:    newRegUser.Id,
		Gmail: newUserGmail,
	}

	helpers.Token = &authInfo

	fmt.Println("Congratulations! You are registered successfully!")

}

func (h Handler) Users() {

	helpers.ClearTerminal()

	users := h.userService.GetUsers()

	fmt.Println(users)
}

func (h Handler) LogOut() {
	helpers.ClearTerminal()

	fmt.Println("LogOut successfully!")

	helpers.Token = nil

}

func (h Handler) Account() {

	helpers.ClearTerminal()

	user, err := h.userService.MyAccount()

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("	 Your Gmail:", user.Gmail,  "	|	 Your password: ", user.Password)
}

func (h Handler) Login() {
	
	helpers.ClearTerminal()
	var LoginUser models.CreateUser

	fmt.Print("Gmailingizni kiriting: ")
	fmt.Scanln(&LoginUser.Gmail)

	fmt.Print("Parolingizni kiriting: ")
	fmt.Scanln(&LoginUser.Password)

	err := h.userService.UserLogin(LoginUser)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Login Successfully!")
	}

}
