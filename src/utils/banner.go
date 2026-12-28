package utils

import (
	"fmt"

	"github.com/fatih/color"
)

var (
	version = "1.0.1"
)

func PrintBanner() {
	banner := `
  ┌─┐┬  ┌─┐┌┬┐┌─┐
  └─┐│  ├─┤ │ ├┤ 
  └─┘┴─┘┴ ┴ ┴ └─┘
`

	fmt.Println(color.CyanString(banner))
	fmt.Println(color.WhiteString(
		fmt.Sprintf("        slate · Terminal Presentation Tool v%s", version),
	))
	fmt.Println(color.YellowString(
		"        https://github.com/rivetron/slate",
	))
	fmt.Println()
}
