// Command analyst-audit reports editorial work without starting the server.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"learnloop/internal/analyst"
)

func report(out io.Writer, area string, onlyGaps bool) error {
	content, err := analyst.CurrentContent()
	if err != nil {
		return fmt.Errorf("课程清单: %w", err)
	}
	plan := content.Audit(time.Now().Format(time.DateOnly))
	if area != "" {
		if _, ok := plan.Areas[area]; !ok {
			return fmt.Errorf("未知领域 %q", area)
		}
	}
	filtered := []analyst.Batch{}
	for _, row := range plan.Rows {
		if area != "" && row.Target.Area != area || onlyGaps && row.Remaining == 0 {
			continue
		}
		filtered = append(filtered, row)
	}
	plan.Rows = filtered
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(plan); err != nil {
		return fmt.Errorf("输出清单: %w", err)
	}
	return nil
}

func candidate(out io.Writer) error {
	c, err := analyst.CurrentContent()
	if err != nil {
		return err
	}
	rows, err := c.Digests()
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rows); err != nil {
		return fmt.Errorf("输出候选摘要: %w", err)
	}
	return nil
}
func main() {
	digests := flag.Bool("digests", false, "仅打印候选内容摘要，供逐项复核差异")
	area := flag.String("area", "", "只列出该领域的目标明细，如 K1、C2、E3")
	gaps := flag.Bool("gaps", false, "明细只列缺少内容的目标")
	flag.Parse()
	var err error
	if *digests {
		err = candidate(os.Stdout)
	} else {
		err = report(os.Stdout, *area, *gaps)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
