package services

import (
	"github.com/sakran2/krapao/internal/database"
	"github.com/sakran2/krapao/internal/models"
)

func ProcessSlip(imageBytes []byte, lineUserID string) error {
	// TODO: ส่ง imageBytes ไปยัง Vision API / OpenAI API
	// ผลลัพธ์สมมติที่ได้จาก AI:
	amount := 120.00
	note := "กะเพราหมูกรอบ ไข่ดาว"
	category := "Food"

	// บันทึกลง Database ด้วย GORM
	transaction := models.Transaction{
		LineUserID: lineUserID,
		Amount:     amount,
		Type:       "EXPENSE",
		Category:   category,
		Note:       note,
	}

	result := database.DB.Create(&transaction)
	return result.Error
}
