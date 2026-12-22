package main

import (
	"tripneedii-api-backend/repository"
	"tripneedii-api-backend/system"
)

func main() {
	_, err := repository.NewDbConnection()
	if err != nil {
		panic("Error connecting to database")
	}

	// เริ่มรัน
	system.StartServer()

}
