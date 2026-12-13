package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// 256 色终端调色板：主色紫、强调青，深色底用于状态栏。
var (
	colorPrimary = lipgloss.Color("212")
	colorAccent  = lipgloss.Color("81")
	colorMuted   = lipgloss.Color("244")
	colorBorder  = lipgloss.Color("62")
	colorTitle   = lipgloss.Color("183")
	colorErr     = lipgloss.Color("203")
	colorOK      = lipgloss.Color("114")
	colorBarBg   = lipgloss.Color("236")
)

var (
	brandStyle      = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)
	taglineStyle    = lipgloss.NewStyle().Foreground(colorMuted)
	activeTab       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("230")).Background(colorPrimary).Padding(0, 1)
	inactiveTab     = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Padding(0, 1)
	dimStyle        = lipgloss.NewStyle().Foreground(colorMuted)
	errStyle        = lipgloss.NewStyle().Foreground(colorErr)
	okStyle         = lipgloss.NewStyle().Foreground(colorOK)
	panelBorder     = lipgloss.NewStyle().Foreground(colorBorder)
	panelTitleStyle = lipgloss.NewStyle().Foreground(colorTitle).Bold(true)
	keyStyle        = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	barStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Background(colorBarBg)
	helpTitleStyle  = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
)

// asciiLogo 是 6 行 "NJUST" 字符画（ANSI Shadow 风格）。
var asciiLogo = []string{
	"███╗   ██╗     ██╗   ██╗ ███████╗████████╗",
	"████╗  ██║     ██║   ██║ ██╔════╝╚══██╔══╝",
	"██╔██╗ ██║     ██║   ██║ ███████╗   ██║   ",
	"██║╚██╗██║██   ██║   ██║ ╚════██║   ██║   ",
	"██║ ╚████║╚██████╔╝   ██║ ███████║   ██║   ",
	"╚═╝  ╚═══╝ ╚═════╝    ╚═╝ ╚══════╝   ╚═╝   ",
}

// logoLines 返回当前终端宽度可容纳的 logo；窄终端退化成单行文字。
func logoLines(width int) []string {
	if width >= 64 {
		return asciiLogo
	}
	return []string{"N J U S T"}
}

// center 把一行按终端显示宽度居中；超宽则截断。
func center(text string, width int) string {
	text = truncateLine(text, width)
	pad := width - runewidth.StringWidth(stripANSI(text))
	if pad <= 0 {
		return text
	}
	left := pad / 2
	return strings.Repeat(" ", left) + text + strings.Repeat(" ", pad-left)
}

// padRight 用空格把一行补到指定显示宽度（不含 ANSI 颜色码）。
func padRight(text string, width int) string {
	text = truncateLine(text, width)
	pad := width - runewidth.StringWidth(stripANSI(text))
	if pad <= 0 {
		return text
	}
	return text + strings.Repeat(" ", pad)
}

// centerBlock 把多行文本作为一个整体居中，避免逐行居中导致左右参差。
func centerBlock(lines []string, width int) []string {
	maxWidth := 0
	for _, line := range lines {
		if w := runewidth.StringWidth(stripANSI(line)); w > maxWidth {
			maxWidth = w
		}
	}
	left := maxInt(0, (width-maxWidth)/2)
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, strings.Repeat(" ", left)+padRight(line, maxWidth))
	}
	return out
}
