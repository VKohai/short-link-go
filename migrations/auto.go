package main

import (
	"os"

	"github.com/vkohai/short-link/internal/auth"
	"github.com/vkohai/short-link/internal/link"
	"github.com/vkohai/short-link/internal/statistic"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load("../.env")
	if err != nil {
		panic(err.Error())
	}
	db, err := gorm.Open(postgres.Open(os.Getenv("DSN")), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	db.AutoMigrate(&link.Link{}, &auth.AuthUser{}, &statistic.Stat{})
}
