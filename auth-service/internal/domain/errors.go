package domain

import "errors"


var ErrorUserNotFound = errors.New("User not found error")
var ErrorUserAlreadyExists = errors.New("User already exists")
var ErrorInvalidCredentials = errors.New("Invalid credentials")
var ErrorTokenNotFound = errors.New("Token not found")
