package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func CmdAdd(args []string) {
	var name, category, purchaseDate string
	var purchasePrice, usefulYears int

	i := 0
	for i < len(args) {
		switch args[i] {
		case "--name":
			i++; name = args[i]
		case "--category":
			i++; category = args[i]
		case "--purchase-price":
			i++; v, err := strconv.Atoi(args[i]); if err != nil {
				fmt.Fprintf(os.Stderr, "购入价格必须为整数\n")
				os.Exit(1)
			}; purchasePrice = v
		case "--purchase-date":
			i++; purchaseDate = args[i]
		case "--useful-years":
			i++; v, err := strconv.Atoi(args[i]); if err != nil {
				fmt.Fprintf(os.Stderr, "使用年限必须为整数\n")
				os.Exit(1)
			}; usefulYears = v
		}
		i++
	}

	if name == "" {
		fmt.Fprintf(os.Stderr, "缺少 --name\n")
		os.Exit(1)
	}
	if !IsValidCategory(category) {
		fmt.Fprintf(os.Stderr, "资产类别无效，必须是: 设备/家具/装修/IT设备/其他\n")
		os.Exit(1)
	}
	if purchasePrice <= 0 {
		fmt.Fprintf(os.Stderr, "购入价格必须大于0\n")
		os.Exit(1)
	}
	pd, err := time.Parse("2006-01-02", purchaseDate)
	if err != nil {
		fmt.Fprintf(os.Stderr, "购入日期格式无效，应为 YYYY-MM-DD\n")
		os.Exit(1)
	}
	if pd.After(time.Now().Truncate(24 * time.Hour)) {
		fmt.Fprintf(os.Stderr, "购入日期不能晚于今天\n")
		os.Exit(1)
	}
	if usefulYears <= 0 {
		fmt.Fprintf(os.Stderr, "预计使用年限必须大于0\n")
		os.Exit(1)
	}

	assets, err := LoadAssets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载数据失败: %v\n", err)
		os.Exit(1)
	}

	asset := Asset{
		ID:            NextID(assets),
		Name:          name,
		Category:      category,
		PurchasePrice: purchasePrice,
		PurchaseDate:  purchaseDate,
		UsefulYears:   usefulYears,
		Status:        "在用",
	}

	assets = append(assets, asset)
	if err := SaveAssets(assets); err != nil {
		fmt.Fprintf(os.Stderr, "保存数据失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("已添加资产 #%d: %s (%s) 购入价 %s 预计使用 %d 年\n",
		asset.ID, asset.Name, asset.Category, FormatPrice(asset.PurchasePrice), asset.UsefulYears)
}

func CmdDepreciation(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "用法: depreciation <ID>\n")
		os.Exit(1)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "ID 必须为整数\n")
		os.Exit(1)
	}

	assets, err := LoadAssets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载数据失败: %v\n", err)
		os.Exit(1)
	}

	asset, _ := FindAssetByID(assets, id)
	if asset == nil {
		fmt.Fprintf(os.Stderr, "未找到资产 #%d\n", id)
		os.Exit(1)
	}

	pd, err := time.Parse("2006-01-02", asset.PurchaseDate)
	if err == nil && pd.After(time.Now().Truncate(24 * time.Hour)) {
		fmt.Fprintf(os.Stderr, "购入日期 %s 晚于今天，无法计算折旧\n", asset.PurchaseDate)
		os.Exit(1)
	}

	now := time.Now()
	bookValue := asset.BookValue(now)
	accumulated := asset.PurchasePrice - bookValue

	fmt.Printf("资产 #%d: %s\n", asset.ID, asset.Name)
	fmt.Printf("  购入价: %s\n", FormatPrice(asset.PurchasePrice))
	fmt.Printf("  累计折旧: %s\n", FormatPrice(accumulated))
	fmt.Printf("  当前账面价值: %s\n", FormatPrice(bookValue))
	fmt.Printf("  状态: %s\n", asset.Status)
}

func CmdRetire(args []string) {
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "用法: retire <ID> --date <日期> --reason <原因>\n")
		os.Exit(1)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "ID 必须为整数\n")
		os.Exit(1)
	}

	var retireDate, reason string
	i := 1
	for i < len(args) {
		switch args[i] {
		case "--date":
			i++; retireDate = args[i]
		case "--reason":
			i++; reason = args[i]
		}
		i++
	}

	if _, err := time.Parse("2006-01-02", retireDate); err != nil {
		fmt.Fprintf(os.Stderr, "报废日期格式无效，应为 YYYY-MM-DD\n")
		os.Exit(1)
	}
	if !IsValidReason(reason) {
		fmt.Fprintf(os.Stderr, "报废原因无效，必须是: 损坏/老化/升级/丢失\n")
		os.Exit(1)
	}

	assets, err := LoadAssets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载数据失败: %v\n", err)
		os.Exit(1)
	}

	asset, _ := FindAssetByID(assets, id)
	if asset == nil {
		fmt.Fprintf(os.Stderr, "未找到资产 #%d\n", id)
		os.Exit(1)
	}
	if asset.Status == "报废" {
		fmt.Fprintf(os.Stderr, "资产 #%d 已经报废\n", id)
		os.Exit(1)
	}

	asset.Status = "报废"
	asset.RetireDate = retireDate
	asset.RetireReason = reason

	if err := SaveAssets(assets); err != nil {
		fmt.Fprintf(os.Stderr, "保存数据失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("已报废资产 #%d: %s (原因: %s, 日期: %s)\n",
		asset.ID, asset.Name, asset.RetireReason, asset.RetireDate)
}

func CmdList(args []string) {
	var category string
	i := 0
	for i < len(args) {
		if args[i] == "--category" && i+1 < len(args) {
			i++; category = args[i]
		}
		i++
	}

	assets, err := LoadAssets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载数据失败: %v\n", err)
		os.Exit(1)
	}

	now := time.Now()
	filtered := make([]Asset, 0)
	for _, a := range assets {
		if category != "" && a.Category != category {
			continue
		}
		filtered = append(filtered, a)
	}

	if len(filtered) == 0 {
		fmt.Println("无匹配资产")
		return
	}

	fmt.Printf("%-4s %-16s %-8s %-14s %-12s %-6s %-10s\n",
		"ID", "名称", "类别", "购入价", "账面价值", "状态", "购入日期")
	fmt.Println("─────────────────────────────────────────────────────────────────")
	for _, a := range filtered {
		bv := a.BookValue(now)
		fmt.Printf("%-4d %-16s %-8s %-14s %-12s %-6s %-10s\n",
			a.ID, a.Name, a.Category, FormatPrice(a.PurchasePrice), FormatPrice(bv), a.Status, a.PurchaseDate)
	}
}

func CmdTotal() {
	assets, err := LoadAssets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载数据失败: %v\n", err)
		os.Exit(1)
	}

	now := time.Now()
	total := 0
	count := 0
	for _, a := range assets {
		if a.Status != "在用" {
			continue
		}
		total += a.BookValue(now)
		count++
	}

	fmt.Printf("在用资产数: %d\n", count)
	fmt.Printf("当前总账面价值: %s\n", FormatPrice(total))
}
