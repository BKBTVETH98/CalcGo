package handler

import (
	"awesomeProject/internal/db"
	"awesomeProject/internal/model"
	"awesomeProject/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

// GetCalc , PostCalc , DeleteCalc , PatchCalc - Это все handler, основная логика обработки запросов
func GetCalc(c *gin.Context) {
	var calc []calcModel.CalculateStruct
	if err := dataBase.Db.Find(&calc).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Не получается найти у меня, йоу -" + err.Error()})
		return
	}

	c.JSON(http.StatusOK, calc)
}

func PostCalc(c *gin.Context) {
	var calcReq calcModel.CalculationsRequests

	if err := c.ShouldBindJSON(&calcReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	result, err := service.CalcExp(calcReq.EXPRESSION)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	calcs := calcModel.CalculateStruct{
		ID:         service.IdForCalc(&service.UIIDs),
		EXPRESSION: calcReq.EXPRESSION,
		RESULT:     result,
	}

	if err := dataBase.Db.Create(&calcs).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "не получается у меня создать, йоу -" + err.Error()})
		return
	}

	c.JSON(201, calcs)
}

func DeleteCalc(c *gin.Context) {
	id := c.Param("id")

	if err := dataBase.Db.Delete(&calcModel.CalculateStruct{}, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "не получилось удалить, йоу - " + err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func PatchCalc(c *gin.Context) {
	var calcReq calcModel.CalculationsRequests

	if err := c.ShouldBindJSON(&calcReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	result, err := service.CalcExp(calcReq.EXPRESSION)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	}

	var calc calcModel.CalculateStruct

	if err := dataBase.Db.First(&calc, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "не получилось найти у меня твой id, наверное ты троишь, йоу - " + err.Error()})
		return
	}

	calc.EXPRESSION = calcReq.EXPRESSION
	calc.RESULT = result

	if err := dataBase.Db.Save(&calc).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, calc)

}
