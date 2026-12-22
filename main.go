package main

import (
	"tripneedii-api-backend/model/query"
	"tripneedii-api-backend/repository"
	"tripneedii-api-backend/system"
)

func main() {
	// 1. เชื่อมต่อฐานข้อมูลตอนเปิดโปรแกรม
	db, err := repository.NewDbConnection()
	if err != nil {
		panic(err)
	}

	// 2. นำ Connection DB ไปส่งให้ตัวช่วย Query ทำงานได้
	query.SetDefault(db)

	// 3. รันเซิร์ฟเวอร์
	system.StartServer()
}
