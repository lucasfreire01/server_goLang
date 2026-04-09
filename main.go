package main

import (
	"log"

	_ "os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/lucasfreire01/server_goLang/config/logger"
	"github.com/lucasfreire01/server_goLang/src/controller"
)

func main() {
  logger.Info("About to start the application")
  err := godotenv.Load()
  if err != nil {
    log.Fatal("Error loading .env file")
  }
  routes := gin.Default()
  controller.InitRoutes(&routes.RouterGroup)
  if err :=routes.Run(":8080"); err != nil{
    log.Fatal(err)
  }
}
