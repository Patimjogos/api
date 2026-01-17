package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dns := "root:123@tcp(127.0.0.1:3307)/tasks_db?charset=utf8mb4&parseTime=True"

	db, err := gorm.Open(mysql.Open(dns), &gorm.Config{})
	if err != nil {
		fmt.Println("erro ao abrir conexão com banco de dados.")
	}

	err = db.AutoMigrate(&Task{})
	if err != nil {
		fmt.Println("erro ao criar banco de dados")
	}
	fmt.Println("banco criado com sucesso.")
	return db
}
