package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/line/line-bot-sdk-go/v7/linebot"
	"github.com/sakran2/krapao/internal/database"
	"github.com/sakran2/krapao/internal/logger"
	"github.com/sakran2/krapao/internal/models"
	"github.com/sakran2/krapao/internal/services"
)

func LineWebhookHandler(w http.ResponseWriter, r *http.Request) {
	bot, err := linebot.New(
		os.Getenv("LINE_CHANNEL_SECRET"),
		os.Getenv("LINE_CHANNEL_TOKEN"),
	)
	if err != nil {
		logger.Error().Err(err).Msg("LineBot setup failed")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	events, err := bot.ParseRequest(r)
	if err != nil {
		if err == linebot.ErrInvalidSignature {
			logger.Warn().Msg("Invalid LINE signature")
			w.WriteHeader(http.StatusBadRequest)
		} else {
			logger.Error().Err(err).Msg("Failed to parse LINE request")
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	// ตอบกลับ LINE ทันที (HTTP 200 OK)
	w.WriteHeader(http.StatusOK)

	for _, event := range events {
		// ใช้ Goroutine เพื่อประมวลผลแยกจาก Thread หลัก
		go func(e *linebot.Event) {
			userID := ""
			if e.Source != nil {
				userID = e.Source.UserID
			}

			switch e.Type {
			case linebot.EventTypeMessage:
				switch message := e.Message.(type) {
				case *linebot.ImageMessage:
					logger.LineEvent("message", userID, "image")
					handleImageMessage(bot, e, message)
				case *linebot.TextMessage:
					logger.LineEvent("message", userID, "text")
					handleTextMessage(bot, e, message)
				}
			case linebot.EventTypePostback:
				logger.LineEvent("postback", userID, "postback")
				handlePostback(bot, e)
			}
		}(event)
	}
}

// handleTextMessage จัดการข้อความที่ผู้ใช้พิมพ์มา
func handleTextMessage(bot *linebot.Client, event *linebot.Event, message *linebot.TextMessage) {
	text := strings.TrimSpace(message.Text)
	textLower := strings.ToLower(text)
	userID := event.Source.UserID

	// คำสั่งสรุปรายรับ-รายจ่าย
	if containsAny(textLower, []string{"สรุป", "ยอด", "summary"}) {
		handleSummaryRequest(bot, event, userID)
		return
	}

	// คำสั่งดูประวัติ
	if containsAny(textLower, []string{"ประวัติ", "history", "รายการ", "ล่าสุด"}) {
		handleHistoryRequest(bot, event, userID)
		return
	}

	// คำสั่งช่วยเหลือ
	if containsAny(textLower, []string{"help", "ช่วย", "วิธีใช้", "คำสั่ง"}) {
		helpText := `📖 วิธีใช้งาน Krapao:

📸 ส่งรูปสลิป - บันทึกรายจ่ายอัตโนมัติ

💬 พิมพ์บันทึก:
• "จ่ายค่ากับข้าว 300 บาท"
• "รับเงินเดือน 25,000"
• "ค่าแท็กซี่ไปทำงาน 150"

📊 คำสั่ง:
• "สรุป" - ดูยอดรายรับ/รายจ่าย
• "ประวัติ" - ดูรายการล่าสุด
• "ช่วย" - แสดงวิธีใช้งาน`
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage(helpText)).Do()
		return
	}

	// ส่งให้ AI วิเคราะห์ข้อความ
	handleAITransaction(bot, event, userID, text)
}

// handleAITransaction ใช้ AI วิเคราะห์ข้อความแล้วบันทึก
func handleAITransaction(bot *linebot.Client, event *linebot.Event, userID string, text string) {
	// เรียก AI วิเคราะห์
	startTime := time.Now()
	analysis, err := services.AnalyzeTextWithOllama(text)
	duration := time.Since(startTime)

	if err != nil {
		logger.Error().
			Err(err).
			Str("user_id", userID).
			Str("text", text).
			Dur("duration", duration).
			Msg("AI text analysis failed")
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage("ขออภัยครับ ระบบขัดข้อง กรุณาลองใหม่")).Do()
		return
	}

	logger.Info().
		Str("user_id", userID).
		Float64("amount", analysis.Amount).
		Str("type", analysis.Type).
		Str("category", analysis.Category).
		Dur("duration", duration).
		Msg("AI text analysis completed")

	// ถ้าไม่พบจำนวนเงิน แสดงว่าไม่ใช่การบันทึกรายการ
	if analysis.Amount <= 0 {
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage("ส่งรูปสลิปมาให้ Krapao ช่วยบันทึกได้เลยครับ!\n\nหรือพิมพ์ เช่น \"จ่ายค่ากับข้าว 300 บาท\"\n\nพิมพ์ \"ช่วย\" เพื่อดูคำสั่งทั้งหมด")).Do()
		return
	}

	// บันทึกลง Database
	tx := models.Transaction{
		LineUserID:    userID,
		Amount:        analysis.Amount,
		Type:          analysis.Type,
		Category:      analysis.Category,
		SubCategory:   analysis.SubCategory,
		Description:   analysis.Description,
		Note:          text, // เก็บข้อความต้นฉบับ
		Merchant:      analysis.Merchant,
		PaymentMethod: analysis.PaymentMethod,
		Tags:          analysis.Tags,
		Status:        "pending",
		Source:        "text",
	}

	// ถ้า AI ระบุวันที่มา
	if analysis.TransactionDate != "" {
		if parsedDate, err := parseDate(analysis.TransactionDate); err == nil {
			tx.TransactionDate = parsedDate
		}
	}

	database.DB.Create(&tx)

	// สร้าง Quick Reply ให้ยืนยัน
	quickReplyItems := createCategoryQuickReplies(tx.ID, tx.Category, tx.Type)

	// emoji ตามประเภท
	emoji := "💸"
	txTypeText := "รายจ่าย"
	if tx.Type == "INCOME" {
		emoji = "💰"
		txTypeText = "รายรับ"
	}

	replyText := fmt.Sprintf(`%s AI วิเคราะห์ได้:
📌 ประเภท: %s
💵 ยอดเงิน: %.2f บาท
📁 หมวดหมู่: %s
📝 รายละเอียด: %s`,
		emoji, txTypeText, tx.Amount, tx.Category, tx.Description)

	if tx.Merchant != "" {
		replyText += fmt.Sprintf("\n🏪 ร้านค้า: %s", tx.Merchant)
	}

	replyText += "\n\nหมวดหมู่ถูกต้องไหมครับ?"

	msg := linebot.NewTextMessage(replyText).WithQuickReplies(linebot.NewQuickReplyItems(quickReplyItems...))
	bot.ReplyMessage(event.ReplyToken, msg).Do()
}

// createCategoryQuickReplies สร้างปุ่ม Quick Reply สำหรับเลือกหมวดหมู่
func createCategoryQuickReplies(txID uint, currentCategory string, txType string) []*linebot.QuickReplyButton {
	quickReplyItems := []*linebot.QuickReplyButton{}

	// ปุ่มยืนยัน
	quickReplyItems = append(quickReplyItems, linebot.NewQuickReplyButton(
		"",
		linebot.NewPostbackAction("✅ ถูกต้อง", fmt.Sprintf("action=confirm&txid=%d", txID), "", "", "", ""),
	))

	// เลือกหมวดหมู่ตามประเภท
	var categories []string
	if txType == "INCOME" {
		categories = models.IncomeCategories
	} else {
		categories = models.ExpenseCategories
	}

	// แสดงแค่ 5 หมวดหมู่ (รวมปุ่มยืนยัน = 6 ปุ่ม ซึ่งเป็น limit ของ LINE)
	count := 0
	for _, cat := range categories {
		if cat != currentCategory && count < 5 {
			quickReplyItems = append(quickReplyItems, linebot.NewQuickReplyButton(
				"",
				linebot.NewPostbackAction(cat, fmt.Sprintf("action=change&txid=%d&cat=%s", txID, cat), "", "", "", ""),
			))
			count++
		}
	}

	return quickReplyItems
}

// parseDate แปลงวันที่จาก string
func parseDate(dateStr string) (*time.Time, error) {
	layouts := []string{
		"2006-01-02",
		"02/01/2006",
		"2/1/2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return &t, nil
		}
	}

	return nil, fmt.Errorf("cannot parse date: %s", dateStr)
}

// handleSummaryRequest สรุปรายรับ-รายจ่าย
func handleSummaryRequest(bot *linebot.Client, event *linebot.Event, userID string) {
	var totalIncome, totalExpense float64
	var incomeCount, expenseCount int64

	// นับรายรับ
	database.DB.Model(&models.Transaction{}).
		Where("line_user_id = ? AND type = ? AND status = ?", userID, "INCOME", "confirmed").
		Select("COALESCE(SUM(amount), 0)").Scan(&totalIncome)
	database.DB.Model(&models.Transaction{}).
		Where("line_user_id = ? AND type = ? AND status = ?", userID, "INCOME", "confirmed").
		Count(&incomeCount)

	// นับรายจ่าย
	database.DB.Model(&models.Transaction{}).
		Where("line_user_id = ? AND type = ? AND status = ?", userID, "EXPENSE", "confirmed").
		Select("COALESCE(SUM(amount), 0)").Scan(&totalExpense)
	database.DB.Model(&models.Transaction{}).
		Where("line_user_id = ? AND type = ? AND status = ?", userID, "EXPENSE", "confirmed").
		Count(&expenseCount)

	// สร้าง Flex Message
	flexMsg := CreateSummaryFlexMessage(totalIncome, totalExpense, incomeCount, expenseCount)
	bot.ReplyMessage(event.ReplyToken, flexMsg).Do()

	logger.Info().
		Str("user_id", userID).
		Float64("income", totalIncome).
		Float64("expense", totalExpense).
		Msg("Summary requested")
}

// handleHistoryRequest ดูประวัติรายการล่าสุด
func handleHistoryRequest(bot *linebot.Client, event *linebot.Event, userID string) {
	var transactions []models.Transaction
	database.DB.Where("line_user_id = ? AND status = ?", userID, "confirmed").
		Order("created_at DESC").
		Limit(5).
		Find(&transactions)

	if len(transactions) == 0 {
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage("ยังไม่มีรายการบันทึกครับ\nส่งรูปสลิปมาเพื่อเริ่มบันทึก!")).Do()
		return
	}

	// สร้าง Flex Message
	flexMsg := CreateHistoryFlexMessage(transactions)
	bot.ReplyMessage(event.ReplyToken, flexMsg).Do()

	logger.Info().
		Str("user_id", userID).
		Int("count", len(transactions)).
		Msg("History requested")
}

// containsAny ตรวจสอบว่า text มีคำใดๆ ใน keywords หรือไม่
func containsAny(text string, keywords []string) bool {
	for _, keyword := range keywords {
		if strings.Contains(text, keyword) {
			return true
		}
	}
	return false
}

func handleImageMessage(bot *linebot.Client, event *linebot.Event, message *linebot.ImageMessage) {
	userID := event.Source.UserID
	log := logger.WithUserID(userID)

	// 1. ดึงรูปจาก LINE
	content, err := bot.GetMessageContent(message.ID).Do()
	if err != nil {
		log.Error().Err(err).Str("message_id", message.ID).Msg("Failed to get image content")
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage("ขออภัยครับ ไม่สามารถดึงรูปได้")).Do()
		return
	}
	defer content.Content.Close()

	imageBytes, err := io.ReadAll(content.Content)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read image content")
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage("ขออภัยครับ ไม่สามารถอ่านรูปได้")).Do()
		return
	}

	log.Debug().Int("size_bytes", len(imageBytes)).Msg("Image received")

	// 2. ส่งไปให้ Ollama วิเคราะห์
	startTime := time.Now()
	analysis, err := services.AnalyzeSlipWithOllama(imageBytes)
	duration := time.Since(startTime)

	if err != nil {
		log.Error().Err(err).Dur("duration", duration).Msg("Failed to analyze slip")
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage("ขออภัยครับ ระบบอ่านสลิปขัดข้อง\n\nกรุณาลองใหม่อีกครั้ง")).Do()
		return
	}

	log.Info().
		Interface("analysis", analysis).
		Dur("duration", duration).
		Msg("Slip analysis completed")

	// 3. ดึงค่าจาก response พร้อมตรวจสอบ
	amount := 0.0
	if v, ok := analysis["amount"].(float64); ok {
		amount = v
	}
	txType := "EXPENSE"
	if v, ok := analysis["type"].(string); ok {
		txType = v
	}
	category := "โอนเงิน"
	if v, ok := analysis["category"].(string); ok {
		category = v
	}
	description := ""
	if v, ok := analysis["description"].(string); ok {
		description = v
	}
	merchant := ""
	if v, ok := analysis["merchant"].(string); ok {
		merchant = v
	}
	referenceNo := ""
	if v, ok := analysis["reference_no"].(string); ok {
		referenceNo = v
	}

	// ถ้าไม่พบยอดเงิน แจ้งผู้ใช้
	if amount == 0 {
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage("ไม่สามารถอ่านยอดเงินจากสลิปได้ กรุณาลองใหม่อีกครั้งครับ")).Do()
		return
	}

	// 4. บันทึกลง Database (สถานะ pending_type รอเลือกประเภท)
	tx := models.Transaction{
		LineUserID:    userID,
		Amount:        amount,
		Type:          txType,     // เก็บค่าที่ AI เดาไว้ก่อน
		Category:      category,
		Description:   description,
		Merchant:      merchant,
		ReferenceNo:   referenceNo,
		PaymentMethod: "transfer",
		Status:        "pending_type", // รอเลือกประเภท
		Source:        "slip",
	}
	database.DB.Create(&tx)

	// 5. สร้าง Quick Reply ให้ผู้ใช้เลือกประเภท (รายรับ/รายจ่าย)
	quickReplyItems := []*linebot.QuickReplyButton{
		linebot.NewQuickReplyButton(
			"",
			linebot.NewPostbackAction("💸 รายจ่าย", fmt.Sprintf("action=set_type&txid=%d&type=EXPENSE", tx.ID), "", "", "", ""),
		),
		linebot.NewQuickReplyButton(
			"",
			linebot.NewPostbackAction("💰 รายรับ", fmt.Sprintf("action=set_type&txid=%d&type=INCOME", tx.ID), "", "", "", ""),
		),
	}

	// 6. ตอบกลับผู้ใช้พร้อม Quick Reply
	replyText := fmt.Sprintf(`📝 อ่านสลิปได้:
💵 ยอดเงิน: %.2f บาท`, tx.Amount)

	if tx.Merchant != "" {
		replyText += fmt.Sprintf("\n🏪 ผู้รับเงิน: %s", tx.Merchant)
	}
	if tx.ReferenceNo != "" {
		replyText += fmt.Sprintf("\n🔖 เลขอ้างอิง: %s", tx.ReferenceNo)
	}

	replyText += "\n\n👇 สลิปนี้เป็นรายรับหรือรายจ่ายครับ?"

	msg := linebot.NewTextMessage(replyText).WithQuickReplies(linebot.NewQuickReplyItems(quickReplyItems...))
	bot.ReplyMessage(event.ReplyToken, msg).Do()
}

// handlePostback จัดการเมื่อผู้ใช้กดปุ่ม Quick Reply
func handlePostback(bot *linebot.Client, event *linebot.Event) {
	data := event.Postback.Data
	params := parsePostbackData(data)

	action := params["action"]
	txID, _ := strconv.ParseUint(params["txid"], 10, 64)

	var tx models.Transaction
	if err := database.DB.First(&tx, txID).Error; err != nil {
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage("ไม่พบรายการนี้ครับ")).Do()
		return
	}

	switch action {
	case "set_type":
		// เลือกประเภท (รายรับ/รายจ่าย) - สำหรับสลิป
		newType := params["type"]
		tx.Type = newType
		tx.Status = "pending_category" // รอเลือกหมวดหมู่
		database.DB.Save(&tx)

		// สร้าง Quick Reply ให้เลือกหมวดหมู่
		quickReplyItems := createCategoryQuickReplies(tx.ID, tx.Category, tx.Type)

		emoji := "💸"
		txTypeText := "รายจ่าย"
		if tx.Type == "INCOME" {
			emoji = "💰"
			txTypeText = "รายรับ"
		}

		replyText := fmt.Sprintf(`%s บันทึกเป็น%s
💵 ยอดเงิน: %.2f บาท
📁 หมวดหมู่: %s

👇 หมวดหมู่ถูกต้องไหมครับ?`, emoji, txTypeText, tx.Amount, tx.Category)

		msg := linebot.NewTextMessage(replyText).WithQuickReplies(linebot.NewQuickReplyItems(quickReplyItems...))
		bot.ReplyMessage(event.ReplyToken, msg).Do()

	case "confirm":
		// ยืนยันหมวดหมู่เดิม
		tx.Status = "confirmed"
		database.DB.Save(&tx)

		emoji := "💸"
		txTypeText := "รายจ่าย"
		if tx.Type == "INCOME" {
			emoji = "💰"
			txTypeText = "รายรับ"
		}

		replyText := fmt.Sprintf("✅ บันทึกเรียบร้อย!\n%s %s: %.2f บาท\n📁 หมวดหมู่: %s", emoji, txTypeText, tx.Amount, tx.Category)
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage(replyText)).Do()

	case "change":
		// เปลี่ยนหมวดหมู่
		newCategory := params["cat"]
		tx.Category = newCategory
		tx.Status = "confirmed"
		database.DB.Save(&tx)

		emoji := "💸"
		txTypeText := "รายจ่าย"
		if tx.Type == "INCOME" {
			emoji = "💰"
			txTypeText = "รายรับ"
		}

		replyText := fmt.Sprintf("✅ บันทึกเรียบร้อย!\n%s %s: %.2f บาท\n📁 หมวดหมู่: %s", emoji, txTypeText, tx.Amount, tx.Category)
		bot.ReplyMessage(event.ReplyToken, linebot.NewTextMessage(replyText)).Do()
	}
}

// parsePostbackData แปลง postback data เป็น map
func parsePostbackData(data string) map[string]string {
	result := make(map[string]string)
	pairs := strings.Split(data, "&")
	for _, pair := range pairs {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) == 2 {
			result[kv[0]] = kv[1]
		}
	}
	return result
}
