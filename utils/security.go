package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword จะเปลี่ยนรหัสผ่านธรรมดาให้กลายเป็นแฮชแปลกๆ ด้วย bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash ตรวจสอบว่ารหัสผ่านที่ส่งมา ตรงกับผลลัพธ์ที่แฮชไว้ในฐานข้อมูลไหม
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
