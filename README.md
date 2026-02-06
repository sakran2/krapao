# Krapao 🍳

LINE Bot สำหรับบันทึกรายรับ-รายจ่ายอัตโนมัติ ด้วย AI

## Features

- 📸 **อ่านสลิปอัตโนมัติ** - ส่งรูปสลิปโอนเงิน AI จะอ่านและบันทึกให้
- 💬 **พิมพ์บันทึก** - พิมพ์ข้อความ เช่น "จ่ายค่ากับข้าว 300 บาท"
- 📊 **สรุปยอด** - ดูรายรับ รายจ่าย และยอดคงเหลือ
- 📋 **ประวัติรายการ** - ดูรายการล่าสุด
- ✅ **ยืนยันหมวดหมู่** - Quick Reply ให้เลือกหมวดหมู่ที่ถูกต้อง

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: net/http (standard library)
- **Database**: PostgreSQL with pgvector
- **ORM**: GORM
- **AI**: Ollama API (Vision Model)
- **Messaging**: LINE Messaging API
- **Logging**: Zerolog

## Project Structure

```
krapao/
├── cmd/
│   └── server/
│       └── main.go          # Entry point
├── internal/
│   ├── database/
│   │   └── database.go      # Database connection
│   ├── handlers/
│   │   ├── line_handler.go  # LINE webhook handlers
│   │   └── flex_message.go  # Flex Message templates
│   ├── logger/
│   │   └── logger.go        # Structured logging
│   ├── models/
│   │   └── transaction.go   # Data models
│   └── services/
│       └── ollama_service.go # AI service
├── .env                     # Environment variables
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Installation

### Prerequisites

- Go 1.21+
- PostgreSQL 14+ (with pgvector extension)
- LINE Messaging API Channel
- Ollama API access

### Setup

1. **Clone repository**
   ```bash
   git clone https://github.com/sakran2/krapao.git
   cd krapao
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Create `.env` file**
   ```env
   APP_PORT=3000
   APP_ENV=development

   DATABASE_URL="postgresql://user:password@localhost:5432/krapao_db?sslmode=disable"

   LINE_CHANNEL_SECRET=your_channel_secret
   LINE_CHANNEL_TOKEN=your_channel_token

   OLLAMA_HOST=https://your-ollama-host.com
   OLLAMA_API_KEY=your_api_key
   AI_MODEL=your_model_name
   ```

4. **Run server**
   ```bash
   go run cmd/server/main.go
   ```

## Usage

### Commands

| Command | Description |
|---------|-------------|
| ส่งรูปสลิป | บันทึกรายการจากสลิปโอนเงิน |
| `จ่ายค่ากับข้าว 300` | บันทึกรายจ่าย |
| `รับเงินเดือน 25000` | บันทึกรายรับ |
| `สรุป` | ดูสรุปรายรับ-รายจ่าย |
| `ประวัติ` | ดูรายการล่าสุด 5 รายการ |
| `ช่วย` | แสดงวิธีใช้งาน |

### Categories

**รายจ่าย:**
- อาหารและเครื่องดื่ม
- เดินทาง/ขนส่ง
- ช้อปปิ้ง
- บิล/ค่าสาธารณูปโภค
- สุขภาพ/การแพทย์
- บันเทิง
- การศึกษา
- โอนเงิน
- อื่นๆ

**รายรับ:**
- เงินเดือน
- โบนัส
- รายได้เสริม
- ขายของ
- รับโอน
- ดอกเบี้ย/ปันผล
- อื่นๆ

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/webhook` | LINE Webhook endpoint |

## Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `APP_PORT` | Server port | No (default: 8080) |
| `APP_ENV` | Environment (development/production) | No |
| `DATABASE_URL` | PostgreSQL connection string | Yes |
| `LINE_CHANNEL_SECRET` | LINE Channel Secret | Yes |
| `LINE_CHANNEL_TOKEN` | LINE Channel Access Token | Yes |
| `OLLAMA_HOST` | Ollama API host URL | Yes |
| `OLLAMA_API_KEY` | Ollama API key | Yes |
| `AI_MODEL` | AI model name | Yes |

## Database Schema

### Transaction Table

| Column | Type | Description |
|--------|------|-------------|
| id | uint | Primary key |
| line_user_id | string | LINE User ID |
| amount | decimal(12,2) | Amount |
| type | varchar(10) | INCOME / EXPENSE |
| category | varchar(50) | Main category |
| sub_category | varchar(50) | Sub category |
| description | text | AI description |
| note | text | Original text |
| merchant | varchar(100) | Merchant name |
| payment_method | varchar(50) | Payment method |
| transaction_date | timestamp | Transaction date |
| reference_no | varchar(50) | Reference number |
| image_url | text | Slip image URL |
| status | varchar(20) | pending/confirmed |
| source | varchar(20) | text/slip |
| tags | text | Tags |
| created_at | timestamp | Created timestamp |
| updated_at | timestamp | Updated timestamp |

## Development

### Run with live reload

```bash
# Install air
go install github.com/cosmtrek/air@latest

# Run
air
```

### Build

```bash
go build -o bin/krapao cmd/server/main.go
```

### Run tests

```bash
go test ./...
```

## License

MIT License

## Author

Sakran
