package model

import restErr "github.com/lucasfreire01/server_goLang/config/restErr"

type userDomain struct {
	Email    string
	Password string
	Name     string
	Age      int8
}

type userDomainInterface interface {
	CreateUser(userDomain) *restErr.Resterr
	UpdateUser(string, userDomain) *restErr.Resterr
	FindUserById(string) (*userDomain, *restErr.Resterr)
	DeleteUser(string) *restErr.Resterr
}
