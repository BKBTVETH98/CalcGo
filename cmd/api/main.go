package main

import (
	"awesomeProject/internal/db"
	"awesomeProject/internal/handler"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"log"
)

func main() {

	dataBase.InitDB() // бд

	// new router
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()        // новый роутер
	router.Use(cors.Default()) // все дефолтный операции с запросом
	router.Use(gin.Recovery())
	router.Use(gin.Logger()) // логгер

	routerGroupCalc := router.Group("/calculations")
	{
		routerGroupCalc.GET("", handler.GetCalc)           // Обработка Get
		routerGroupCalc.POST("", handler.PostCalc)         // Обработка Post
		routerGroupCalc.DELETE("/:id", handler.DeleteCalc) // Обработка Delete
		routerGroupCalc.PATCH("/:id", handler.PatchCalc)   // Обработка Patch - изменение

	}

	err := router.Run(":8080")
	if err != nil {
		log.Fatalf("Не удалось запустить роутер %v", err)
	} // Я сказал стартуем)

}
