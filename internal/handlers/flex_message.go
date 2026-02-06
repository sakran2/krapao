package handlers

import (
	"fmt"
	"time"

	"github.com/line/line-bot-sdk-go/v7/linebot"
	"github.com/sakran2/krapao/internal/models"
)

// CreateSummaryFlexMessage สร้าง Flex Message สำหรับสรุปยอด
func CreateSummaryFlexMessage(totalIncome, totalExpense float64, incomeCount, expenseCount int64) *linebot.FlexMessage {
	balance := totalIncome - totalExpense

	// สีตามยอดคงเหลือ
	balanceColor := "#06C755" // เขียว
	if balance < 0 {
		balanceColor = "#FF5551" // แดง
	}

	// Format ตัวเลข
	incomeStr := formatMoney(totalIncome)
	expenseStr := formatMoney(totalExpense)
	balanceStr := formatMoney(balance)

	container := &linebot.BubbleContainer{
		Type: linebot.FlexContainerTypeBubble,
		Size: linebot.FlexBubbleSizeTypeMega,
		Header: &linebot.BoxComponent{
			Type:   linebot.FlexComponentTypeBox,
			Layout: linebot.FlexBoxLayoutTypeVertical,
			Contents: []linebot.FlexComponent{
				&linebot.TextComponent{
					Type:   linebot.FlexComponentTypeText,
					Text:   "📊 สรุปบัญชี",
					Weight: linebot.FlexTextWeightTypeBold,
					Size:   linebot.FlexTextSizeTypeXl,
					Color:  "#1DB446",
				},
				&linebot.TextComponent{
					Type:  linebot.FlexComponentTypeText,
					Text:  time.Now().Format("ข้อมูล ณ วันที่ 02/01/2006"),
					Size:  linebot.FlexTextSizeTypeSm,
					Color: "#AAAAAA",
				},
			},
			BackgroundColor: "#F5F5F5",
			PaddingAll:      "20px",
		},
		Body: &linebot.BoxComponent{
			Type:   linebot.FlexComponentTypeBox,
			Layout: linebot.FlexBoxLayoutTypeVertical,
			Contents: []linebot.FlexComponent{
				// รายรับ
				createSummaryRow("💰 รายรับ", incomeStr, "#06C755", fmt.Sprintf("%d รายการ", incomeCount)),
				// Separator
				&linebot.SeparatorComponent{
					Type:   linebot.FlexComponentTypeSeparator,
					Margin: linebot.FlexComponentMarginTypeLg,
				},
				// รายจ่าย
				createSummaryRow("💸 รายจ่าย", expenseStr, "#FF5551", fmt.Sprintf("%d รายการ", expenseCount)),
				// Separator
				&linebot.SeparatorComponent{
					Type:   linebot.FlexComponentTypeSeparator,
					Margin: linebot.FlexComponentMarginTypeLg,
				},
				// คงเหลือ
				&linebot.BoxComponent{
					Type:    linebot.FlexComponentTypeBox,
					Layout:  linebot.FlexBoxLayoutTypeVertical,
					Margin:  linebot.FlexComponentMarginTypeLg,
					Spacing: linebot.FlexComponentSpacingTypeSm,
					Contents: []linebot.FlexComponent{
						&linebot.TextComponent{
							Type:  linebot.FlexComponentTypeText,
							Text:  "คงเหลือ",
							Size:  linebot.FlexTextSizeTypeMd,
							Color: "#555555",
						},
						&linebot.TextComponent{
							Type:   linebot.FlexComponentTypeText,
							Text:   balanceStr + " บาท",
							Size:   linebot.FlexTextSizeTypeXxl,
							Weight: linebot.FlexTextWeightTypeBold,
							Color:  balanceColor,
						},
					},
				},
			},
			PaddingAll: "20px",
		},
		Footer: &linebot.BoxComponent{
			Type:   linebot.FlexComponentTypeBox,
			Layout: linebot.FlexBoxLayoutTypeHorizontal,
			Contents: []linebot.FlexComponent{
				&linebot.ButtonComponent{
					Type:   linebot.FlexComponentTypeButton,
					Style:  linebot.FlexButtonStyleTypeLink,
					Height: linebot.FlexButtonHeightTypeSm,
					Action: &linebot.MessageAction{
						Label: "📋 ดูประวัติ",
						Text:  "ประวัติ",
					},
				},
			},
		},
	}

	return linebot.NewFlexMessage("สรุปบัญชี", container)
}

// CreateHistoryFlexMessage สร้าง Flex Message สำหรับประวัติรายการ
func CreateHistoryFlexMessage(transactions []models.Transaction) *linebot.FlexMessage {
	// สร้าง content สำหรับแต่ละรายการ
	contents := []linebot.FlexComponent{
		&linebot.TextComponent{
			Type:   linebot.FlexComponentTypeText,
			Text:   "📋 รายการล่าสุด",
			Weight: linebot.FlexTextWeightTypeBold,
			Size:   linebot.FlexTextSizeTypeLg,
			Color:  "#1DB446",
		},
		&linebot.SeparatorComponent{
			Type:   linebot.FlexComponentTypeSeparator,
			Margin: linebot.FlexComponentMarginTypeMd,
		},
	}

	for _, tx := range transactions {
		contents = append(contents, createTransactionRow(tx))
	}

	container := &linebot.BubbleContainer{
		Type: linebot.FlexContainerTypeBubble,
		Size: linebot.FlexBubbleSizeTypeMega,
		Body: &linebot.BoxComponent{
			Type:       linebot.FlexComponentTypeBox,
			Layout:     linebot.FlexBoxLayoutTypeVertical,
			Contents:   contents,
			PaddingAll: "20px",
			Spacing:    linebot.FlexComponentSpacingTypeMd,
		},
	}

	return linebot.NewFlexMessage("ประวัติรายการ", container)
}

// createSummaryRow สร้างแถวสำหรับสรุป
func createSummaryRow(label, amount, color, subText string) *linebot.BoxComponent {
	return &linebot.BoxComponent{
		Type:    linebot.FlexComponentTypeBox,
		Layout:  linebot.FlexBoxLayoutTypeHorizontal,
		Margin:  linebot.FlexComponentMarginTypeLg,
		Spacing: linebot.FlexComponentSpacingTypeSm,
		Contents: []linebot.FlexComponent{
			&linebot.BoxComponent{
				Type:   linebot.FlexComponentTypeBox,
				Layout: linebot.FlexBoxLayoutTypeVertical,
				Flex:   linebot.IntPtr(1),
				Contents: []linebot.FlexComponent{
					&linebot.TextComponent{
						Type:  linebot.FlexComponentTypeText,
						Text:  label,
						Size:  linebot.FlexTextSizeTypeMd,
						Color: "#555555",
					},
					&linebot.TextComponent{
						Type:  linebot.FlexComponentTypeText,
						Text:  subText,
						Size:  linebot.FlexTextSizeTypeXs,
						Color: "#AAAAAA",
					},
				},
			},
			&linebot.TextComponent{
				Type:   linebot.FlexComponentTypeText,
				Text:   amount + " บาท",
				Size:   linebot.FlexTextSizeTypeLg,
				Weight: linebot.FlexTextWeightTypeBold,
				Color:  color,
				Align:  linebot.FlexComponentAlignTypeEnd,
				Flex:   linebot.IntPtr(1),
			},
		},
	}
}

// createTransactionRow สร้างแถวสำหรับรายการ
func createTransactionRow(tx models.Transaction) *linebot.BoxComponent {
	emoji := "💸"
	color := "#FF5551"
	sign := "-"
	if tx.Type == "INCOME" {
		emoji = "💰"
		color = "#06C755"
		sign = "+"
	}

	return &linebot.BoxComponent{
		Type:    linebot.FlexComponentTypeBox,
		Layout:  linebot.FlexBoxLayoutTypeHorizontal,
		Margin:  linebot.FlexComponentMarginTypeMd,
		Spacing: linebot.FlexComponentSpacingTypeSm,
		Contents: []linebot.FlexComponent{
			&linebot.TextComponent{
				Type: linebot.FlexComponentTypeText,
				Text: emoji,
				Flex: linebot.IntPtr(0),
			},
			&linebot.BoxComponent{
				Type:   linebot.FlexComponentTypeBox,
				Layout: linebot.FlexBoxLayoutTypeVertical,
				Flex:   linebot.IntPtr(3),
				Contents: []linebot.FlexComponent{
					&linebot.TextComponent{
						Type:   linebot.FlexComponentTypeText,
						Text:   tx.Category,
						Size:   linebot.FlexTextSizeTypeSm,
						Weight: linebot.FlexTextWeightTypeBold,
					},
					&linebot.TextComponent{
						Type:  linebot.FlexComponentTypeText,
						Text:  tx.CreatedAt.Format("02/01/2006 15:04"),
						Size:  linebot.FlexTextSizeTypeXs,
						Color: "#AAAAAA",
					},
				},
			},
			&linebot.TextComponent{
				Type:   linebot.FlexComponentTypeText,
				Text:   fmt.Sprintf("%s%s", sign, formatMoney(tx.Amount)),
				Size:   linebot.FlexTextSizeTypeSm,
				Weight: linebot.FlexTextWeightTypeBold,
				Color:  color,
				Align:  linebot.FlexComponentAlignTypeEnd,
				Flex:   linebot.IntPtr(2),
			},
		},
	}
}

// formatMoney format ตัวเลขเงิน
func formatMoney(amount float64) string {
	if amount < 0 {
		return fmt.Sprintf("-%.2f", -amount)
	}
	return fmt.Sprintf("%.2f", amount)
}
