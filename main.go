package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"plant-log/internal/care"
	"plant-log/internal/log"
	"plant-log/internal/report"
)

func run() error {
	logPath := flag.String("log", "", "path to care-log CSV")
	byStr := flag.String("by", "", "target date YYYY-MM-DD (default today)")
	flag.Parse()

	if *logPath == "" {
		return fmt.Errorf("missing -log path")
	}

	byDate := time.Now()
	if *byStr != "" {
		d, err := time.Parse(care.DateLayout, *byStr)
		if err != nil {
			return fmt.Errorf("invalid -by date: %w", err)
		}
		byDate = d
	}

	entries, err := log.ParseLog(*logPath)
	if err != nil {
		return fmt.Errorf("parse log: %w", err)
	}

	due := report.DueReport(entries, byDate)

	fmt.Printf("养护日记浇水提醒 — 目标日期 %s\n", byDate.Format(care.DateLayout))
	fmt.Printf("记录条数: %d\n", len(entries))
	if len(due.Overdue) == 0 && len(due.Soon) == 0 {
		fmt.Println("暂无需要浇水的植物，继续保持～")
		return nil
	}
	if len(due.Overdue) > 0 {
		fmt.Println("\n【已逾期 / 需要浇水】")
		for _, it := range due.Overdue {
			if it.LastWater == "" {
				fmt.Printf("  %s (%s): 从未记录浇水\n", it.Plant, it.Species)
			} else {
				fmt.Printf("  %s (%s): 上次 %s, 已逾期 %d 天\n", it.Plant, it.Species, it.LastWater, -it.DaysLeft)
			}
		}
	}
	if len(due.Soon) > 0 {
		fmt.Println("\n【即将到期】")
		for _, it := range due.Soon {
			fmt.Printf("  %s (%s): 下次 %s, 还有 %d 天\n", it.Plant, it.Species, it.NextWater, it.DaysLeft)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
