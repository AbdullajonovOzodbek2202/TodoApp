package cache

import "todo/src/models"

type CacheData struct {
	OtpCode string
	NewUser models.CreateUser
}

var Cache = make(map[string]CacheData)
