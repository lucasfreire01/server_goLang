package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lucasfreire01/server_goLang/config/logger"
	validation "github.com/lucasfreire01/server_goLang/config/validate_user"
	"github.com/lucasfreire01/server_goLang/src/controller/model/request"
	"github.com/lucasfreire01/server_goLang/src/controller/model/response"
	"go.uber.org/zap/zapcore"
)

func CreateUser(c *gin.Context){
	logger.Info("Init CreateUser Controller",
	zapcore.Field{
		Key: "journey",
		String: "createUser",
	})
	var userRequest request.UserRequest
	if err := c.ShouldBindJSON(&userRequest); err != nil{
		logger.Error("error trying to validate user info", err, zapcore.Field{
			Key: "journey",
			String: "createUser",
		})
		errRest := validation.ValidateUserError(err)
		c.JSON(errRest.Code, errRest)

		return
	}
	response := response.UserResponse{
		Id: "123",
		Email: userRequest.Email,
		Name: userRequest.Name,
		Age: userRequest.Age,
	}
	logger.Info("User create success", zapcore.Field{
		Key: "journey",
		String: "createUser",
	})
	
	c.JSON(http.StatusOK, response)
}
