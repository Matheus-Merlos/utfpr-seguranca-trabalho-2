package cli

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	greenColor  = lipgloss.Color("#86c38a")
	yellowColor = lipgloss.Color("#ffd6b1")
	cyanColor   = lipgloss.Color("#85befd")
	redColor    = lipgloss.Color("#fc5ef0")
	grayColor   = lipgloss.Color("#444444")

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(cyanColor).
			BorderStyle(lipgloss.DoubleBorder()).
			BorderForeground(cyanColor).
			Padding(0, 2)

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(greenColor)

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(redColor)

	labelStyle = lipgloss.NewStyle().
			Foreground(cyanColor)

	valueStyle = lipgloss.NewStyle().
			Foreground(greenColor)

	dotsStyle = lipgloss.NewStyle().
			Foreground(grayColor)

	messageBoxStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(yellowColor).
			Padding(1, 2).
			MarginTop(1)

	warningStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(yellowColor)
)

func PrintHeader(title string) {
	fmt.Println(headerStyle.Render(title))
}

func PrintSuccess(msg string) {
	fmt.Println(successStyle.Render("✓ " + msg))
}

func PrintError(msg string) {
	fmt.Println(errorStyle.Render("✗ " + msg))
}

func PrintWarning(msg string) {
	fmt.Println(warningStyle.Render("⚠ " + msg))
}

func FormatStatusLine(label, status string, width int) string {
	styledLabel := labelStyle.Render(label)
	styledStatus := valueStyle.Render(status)

	labelLen := len(label)
	statusLen := len(status)
	dotsCount := max(width-labelLen-statusLen-4, 1)

	dots := dotsStyle.Render(strings.Repeat(".", dotsCount))

	return fmt.Sprintf("%s %s %s %s", successStyle.Render("✓"), styledLabel, dots, styledStatus)
}

func PrintMessageBox(title, content string) {
	titleStyled := warningStyle.Render(title)
	box := messageBoxStyle.Render(content)
	fmt.Println(titleStyled)
	fmt.Println(box)
}
