package dataBase

import (
	"awesomeProject/internal/model"
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
)

var Db *gorm.DB

func InitDB() {

	dsn := "host=localhost user=user password=user dbname=postgres port=5432 sslmode=disable" //строка подключения

	var err error

	Db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{}) // открываем подключение к бд

	if err != nil {
		log.Fatalf("Нет коннекта к бд, йоу - %v", err) //обработка ошибки коннекта
	}

	fmt.Println("Фиксируем коннект к бд - йоу ")

	if err := Db.AutoMigrate(&calcModel.CalculateStruct{}); err != nil {
		log.Fatalf("Нет миграции, йоу - %v", err)
	}

}
