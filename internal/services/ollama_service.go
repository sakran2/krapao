package services

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/sakran2/krapao/internal/logger"
)

type OllamaRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Format   string    `json:"format"`
}

type Message struct {
	Role    string   `json:"role"`
	Content string   `json:"content"`
	Images  []string `json:"images,omitempty"`
}

// TransactionAnalysis ผลลัพธ์จากการวิเคราะห์ข้อความด้วย AI
type TransactionAnalysis struct {
	Type            string          `json:"type"`             // "INCOME" หรือ "EXPENSE"
	Amount          float64         `json:"amount"`           // จำนวนเงิน
	Category        string          `json:"category"`         // หมวดหมู่หลัก
	SubCategory     string          `json:"sub_category"`     // หมวดหมู่ย่อย
	Description     string          `json:"description"`      // คำอธิบาย
	Merchant        string          `json:"merchant"`         // ชื่อร้านค้า/ผู้รับเงิน
	PaymentMethod   string          `json:"payment_method"`   // วิธีชำระ
	TransactionDate string          `json:"transaction_date"` // วันที่ (ถ้าระบุ)
	ReferenceNo     string          `json:"reference_no"`     // เลขอ้างอิง
	TagsRaw         json.RawMessage `json:"tags"`             // tags (อาจเป็น string หรือ array)
	Tags            string          `json:"-"`                // tags แปลงเป็น string แล้ว
	Confidence      float64         `json:"confidence"`       // ความมั่นใจ 0-1
}

// ParseTags แปลง TagsRaw เป็น string
func (t *TransactionAnalysis) ParseTags() {
	if t.TagsRaw == nil {
		return
	}

	// ลอง parse เป็น string ก่อน
	var tagsStr string
	if err := json.Unmarshal(t.TagsRaw, &tagsStr); err == nil {
		t.Tags = tagsStr
		return
	}

	// ถ้าไม่ใช่ string ลอง parse เป็น array
	var tagsArr []string
	if err := json.Unmarshal(t.TagsRaw, &tagsArr); err == nil {
		t.Tags = strings.Join(tagsArr, ", ")
		return
	}

	// ถ้า parse ไม่ได้เลย ใช้ค่าว่าง
	t.Tags = ""
}

// AnalyzeTextWithOllama วิเคราะห์ข้อความด้วย AI เพื่อจำแนกรายรับ-รายจ่าย
func AnalyzeTextWithOllama(text string) (*TransactionAnalysis, error) {
	prompt := fmt.Sprintf(`วิเคราะห์ข้อความนี้และแยกข้อมูลธุรกรรมการเงิน:
"%s"

ตอบเป็น JSON เท่านั้น ตามโครงสร้างนี้:
{
  "type": "INCOME" หรือ "EXPENSE" (รายรับหรือรายจ่าย),
  "amount": ตัวเลขจำนวนเงิน (float, ถ้าไม่ระบุให้เป็น 0),
  "category": หมวดหมู่หลัก (เลือกจาก: อาหารและเครื่องดื่ม, เดินทาง/ขนส่ง, ช้อปปิ้ง, บิล/ค่าสาธารณูปโภค, สุขภาพ/การแพทย์, บันเทิง, การศึกษา, โอนเงิน, เงินเดือน, โบนัส, รายได้เสริม, ขายของ, รับโอน, ดอกเบี้ย/ปันผล, อื่นๆ),
  "sub_category": หมวดหมู่ย่อย (เช่น กาแฟ, แท็กซี่, ค่าไฟ),
  "description": คำอธิบายสั้นๆ,
  "merchant": ชื่อร้านค้าหรือผู้รับเงิน (ถ้ามี),
  "payment_method": วิธีชำระ (cash, transfer, credit, promptpay, หรืออื่นๆ),
  "transaction_date": วันที่ทำรายการ format "YYYY-MM-DD" (ถ้าระบุ, ถ้าไม่ระบุให้เป็น ""),
  "tags": tags ที่เกี่ยวข้อง คั่นด้วย comma,
  "confidence": ความมั่นใจในการวิเคราะห์ 0.0-1.0
}

กฎการวิเคราะห์:
- "จ่าย", "ซื้อ", "ค่า" = EXPENSE (รายจ่าย)
- "รับ", "ได้", "เงินเดือน", "โบนัส" = INCOME (รายรับ)
- ถ้าไม่ชัดเจนให้เป็น EXPENSE
- ถ้าไม่มีจำนวนเงิน amount = 0`, text)

	return callOllamaAPI(prompt, nil)
}

// AnalyzeSlipWithOllama วิเคราะห์รูปสลิปด้วย AI
func AnalyzeSlipWithOllama(imageBytes []byte) (map[string]interface{}, error) {
	base64Image := base64.StdEncoding.EncodeToString(imageBytes)

	prompt := `วิเคราะห์รูปสลิปโอนเงินนี้และแยกข้อมูล:

ตอบเป็น JSON เท่านั้น ตามโครงสร้างนี้:
{
  "type": "INCOME" หรือ "EXPENSE" (ถ้าเป็นสลิปโอนออกให้เป็น EXPENSE, ถ้าเป็นสลิปรับเงินให้เป็น INCOME),
  "amount": ตัวเลขจำนวนเงิน (float),
  "category": หมวดหมู่ (เช่น โอนเงิน, ชำระบิล, ซื้อสินค้า),
  "sub_category": หมวดหมู่ย่อย,
  "description": คำอธิบาย,
  "merchant": ชื่อผู้รับเงิน/ร้านค้า,
  "payment_method": "transfer",
  "transaction_date": วันที่จากสลิป format "YYYY-MM-DD",
  "reference_no": เลขอ้างอิงจากสลิป,
  "tags": tags ที่เกี่ยวข้อง,
  "confidence": ความมั่นใจ 0.0-1.0
}`

	result, err := callOllamaAPI(prompt, &base64Image)
	if err != nil {
		return nil, err
	}

	// แปลง struct เป็น map
	jsonBytes, _ := json.Marshal(result)
	var resultMap map[string]interface{}
	json.Unmarshal(jsonBytes, &resultMap)

	return resultMap, nil
}

// callOllamaAPI เรียก Ollama API
func callOllamaAPI(prompt string, base64Image *string) (*TransactionAnalysis, error) {
	msg := Message{
		Role:    "user",
		Content: prompt,
	}

	if base64Image != nil {
		msg.Images = []string{*base64Image}
	}

	reqBody := OllamaRequest{
		Model:    os.Getenv("AI_MODEL"),
		Stream:   false,
		Format:   "json",
		Messages: []Message{msg},
	}

	jsonData, _ := json.Marshal(reqBody)

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	req, err := http.NewRequest("POST", os.Getenv("OLLAMA_HOST")+"/api/chat", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+os.Getenv("OLLAMA_API_KEY"))

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// Parse Ollama response
	var ollamaResp struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}

	if err := json.Unmarshal(body, &ollamaResp); err != nil {
		return nil, fmt.Errorf("failed to parse ollama response: %v", err)
	}

	// Parse AI content
	var result TransactionAnalysis
	if err := json.Unmarshal([]byte(ollamaResp.Message.Content), &result); err != nil {
		logger.Error().
			Err(err).
			Str("raw_content", ollamaResp.Message.Content).
			Msg("Failed to parse AI content")
		return nil, fmt.Errorf("failed to parse AI content: %v", err)
	}

	// แปลง tags จาก array/string เป็น string
	result.ParseTags()

	logger.Debug().
		Str("type", result.Type).
		Float64("amount", result.Amount).
		Str("category", result.Category).
		Float64("confidence", result.Confidence).
		Msg("AI analysis result")

	return &result, nil
}
