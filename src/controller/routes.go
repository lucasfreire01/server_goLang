package controller

import (
	"github.com/gin-gonic/gin"
	ctrl "github.com/lucasfreire01/server_goLang/src/controller/controler"
)

func InitRoutes(r *gin.RouterGroup){
    r.GET("/getUserById/:userId", ctrl.FindeUserById)
    r.GET("/getUserByEmail/:userEmail", ctrl.FindEmailById)
    r.POST("/createUser", ctrl.CreateUser)
    r.PUT("/updateUser", ctrl.UpdateUser)
    r.DELETE("/deleteUser/:userId", ctrl.DeleteUser)
}
