package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"circosheat/internal/desktop"
	"circosheat/internal/heatmap"
)

//go:embed examples/demo.csv
var demo []byte

func runCLI(args []string) error {
	const usage = "CircosHeatGUI.exe input.csv output.pdf"
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(usage)
		return nil
	}
	if len(args) != 2 || args[0] == "" || strings.HasPrefix(args[0], "-") || strings.HasPrefix(args[1], "-") {
		return fmt.Errorf("用法：%s", usage)
	}
	d, err := heatmap.Open(args[0])
	if err != nil {
		return err
	}
	chart, err := d.Layout(heatmap.Defaults())
	if err != nil {
		return err
	}
	if err = chart.SavePDF(args[1]); err != nil {
		return err
	}
	fmt.Println("已生成。", args[1])
	return nil
}

func main() {
	if len(os.Args) > 1 {
		if err := runCLI(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}
	if err := desktop.Run(demo); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
