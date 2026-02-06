package models

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model

	// ข้อมูลผู้ใช้
	LineUserID string `gorm:"index;not null" json:"line_user_id"` // LINE User ID

	// ข้อมูลธุรกรรม
	Amount float64 `gorm:"type:decimal(12,2);not null" json:"amount"` // จำนวนเงิน
	Type   string  `gorm:"type:varchar(10);not null;index" json:"type"` // "INCOME" หรือ "EXPENSE"

	// หมวดหมู่และรายละเอียด
	Category    string `gorm:"type:varchar(50);index" json:"category"`     // หมวดหมู่หลัก
	SubCategory string `gorm:"type:varchar(50)" json:"sub_category"`       // หมวดหมู่ย่อย (ถ้ามี)
	Description string `gorm:"type:text" json:"description"`               // คำอธิบายจาก AI
	Note        string `gorm:"type:text" json:"note"`                      // ข้อความต้นฉบับที่ผู้ใช้พิมพ์

	// ข้อมูลเพิ่มเติมสำหรับการวิเคราะห์
	Merchant    string     `gorm:"type:varchar(100)" json:"merchant"`      // ชื่อร้านค้า/ผู้รับเงิน
	PaymentMethod string   `gorm:"type:varchar(50)" json:"payment_method"` // วิธีชำระ: cash, transfer, credit
	TransactionDate *time.Time `gorm:"index" json:"transaction_date"`      // วันที่ทำรายการ (ถ้าระบุ)

	// ข้อมูลจากสลิป
	ImageURL    string `gorm:"type:text" json:"image_url"`      // URL รูปสลิป
	ReferenceNo string `gorm:"type:varchar(50)" json:"reference_no"` // เลขอ้างอิงจากสลิป

	// สถานะ
	Status   string `gorm:"type:varchar(20);default:'pending';index" json:"status"` // pending, confirmed, cancelled
	Source   string `gorm:"type:varchar(20);default:'text'" json:"source"`          // text, slip, manual

	// Tags สำหรับการค้นหา
	Tags string `gorm:"type:text" json:"tags"` // comma separated tags
}

// หมวดหมู่รายจ่าย
var ExpenseCategories = []string{
	"อาหารและเครื่องดื่ม",
	"เดินทาง/ขนส่ง",
	"ช้อปปิ้ง",
	"บิล/ค่าสาธารณูปโภค",
	"สุขภาพ/การแพทย์",
	"บันเทิง",
	"การศึกษา",
	"โอนเงิน",
	"อื่นๆ",
}

// หมวดหมู่รายรับ
var IncomeCategories = []string{
	"เงินเดือน",
	"โบนัส",
	"รายได้เสริม",
	"ขายของ",
	"รับโอน",
	"ดอกเบี้ย/ปันผล",
	"อื่นๆ",
}

// Categories รวมทุกหมวดหมู่ (สำหรับ backward compatibility)
var Categories = append(ExpenseCategories, IncomeCategories...)
