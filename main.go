package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "add":
		CmdAdd(args)
	case "depreciation":
		CmdDepreciation(args)
	case "retire":
		CmdRetire(args)
	case "list":
		CmdList(args)
	case "total":
		CmdTotal()
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("咖啡馆固定资产管理工具")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  add          添加资产")
	fmt.Println("  depreciation 计算资产折旧/账面价值")
	fmt.Println("  retire       报废资产")
	fmt.Println("  list         列出资产")
	fmt.Println("  total        汇总在用资产总账面价值")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  add --name <名称> --category <类别> --purchase-price <价格(分)> --purchase-date <YYYY-MM-DD> --useful-years <年>")
	fmt.Println("  depreciation <ID>")
	fmt.Println("  retire <ID> --date <YYYY-MM-DD> --reason <原因>")
	fmt.Println("  list [--category <类别>]")
	fmt.Println("  total")
	fmt.Println()
	fmt.Println("资产类别: 设备/家具/装修/IT设备/其他")
	fmt.Println("报废原因: 损坏/老化/升级/丢失")
}
