package main

import (
	"fmt"
	"time"
)

var ValidCategories = [5]string{"设备", "家具", "装修", "IT设备", "其他"}
var ValidReasons = [4]string{"损坏", "老化", "升级", "丢失"}

type Asset struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	Category       string    `json:"category"`
	PurchasePrice  int       `json:"purchase_price"`
	PurchaseDate   string    `json:"purchase_date"`
	UsefulYears    int       `json:"useful_years"`
	Status         string    `json:"status"`
	RetireDate     string    `json:"retire_date,omitempty"`
	RetireReason   string    `json:"retire_reason,omitempty"`
}

func IsValidCategory(cat string) bool {
	for _, c := range ValidCategories {
		if c == cat {
			return true
		}
	}
	return false
}

func IsValidReason(reason string) bool {
	for _, r := range ValidReasons {
		if r == reason {
			return true
		}
	}
	return false
}

func (a *Asset) MonthlyDepreciation() int {
	totalMonths := a.UsefulYears * 12
	if totalMonths <= 0 {
		return 0
	}
	return a.PurchasePrice / totalMonths
}

func (a *Asset) BookValue(at time.Time) int {
	if a.Status == "报废" {
		return 0
	}
	purchaseDate, err := time.Parse("2006-01-02", a.PurchaseDate)
	if err != nil {
		return a.PurchasePrice
	}
	months := monthsBetween(purchaseDate, at)
	totalMonths := a.UsefulYears * 12
	if months >= totalMonths {
		return 0
	}
	depreciated := months * a.MonthlyDepreciation()
	bookValue := a.PurchasePrice - depreciated
	if bookValue < 0 {
		return 0
	}
	return bookValue
}

func monthsBetween(start, end time.Time) int {
	years := end.Year() - start.Year()
	months := int(end.Month()) - int(start.Month())
	total := years*12 + months
	if total < 0 {
		return 0
	}
	return total
}

func FormatPrice(fen int) string {
	yuan := fen / 100
	remain := fen % 100
	if remain < 0 {
		remain = -remain
	}
	return fmt.Sprintf("%d.%02d元", yuan, remain)
}
