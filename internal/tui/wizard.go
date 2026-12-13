package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// wizardView 是首次使用向导：登录 → 同步 → 进入课表。
func (m *Model) wizardView() string {
	step := m.wizard
	title := "开始使用 · 1/3 登录"
	switch step {
	case 2:
		title = "开始使用 · 2/3 同步"
	case 3:
		title = "开始使用 · 3/3 完成"
	}
	var body []string
	switch step {
	case 1:
		if m.pendingSingle != "" {
			body = []string{"", "  账号已在其他设备登录（单处登录限制）。", "", "  按 y 继续登录，按 n 取消。"}
		} else if m.login != nil {
			body = m.loginViewLines()
		} else {
			body = []string{"", "  按 Enter 或 l 登录统一身份认证。", "  Esc 跳过引导，直接进入主界面。", ""}
		}
	case 2:
		if m.errText != "" {
			body = []string{
				"",
				"  登录成功，但同步失败：",
				"  " + truncateLine(m.errText, 64),
				"",
				"  按 s 重试，按 Enter 跳过同步。",
			}
		} else {
			body = []string{
				"",
				"  ✓ 登录成功",
				"  正在同步课表、考试与成绩…",
				"",
			}
		}
	case 3:
		body = []string{
			"",
			"  ✓ 登录并同步完成",
			"",
			fmt.Sprintf("  课表 %d 门 · 考试 %d 场 · 成绩 %d 条", countCourses(m.schedule), len(m.exams), len(m.scores)),
			"",
			"  按 Enter 查看本周课表。",
			"  Esc 跳过引导，进入主界面。",
			"",
		}
	}

	cardWidth := m.width - 6
	if cardWidth > 86 {
		cardWidth = 86
	}
	if cardWidth < 28 {
		cardWidth = maxInt(20, m.width)
	}
	dots := make([]string, 3)
	for i := range dots {
		if i+1 == step {
			dots[i] = keyStyle.Render("●")
		} else {
			dots[i] = dimStyle.Render("○")
		}
	}
	var lines []string
	lines = append(lines,
		center(brandStyle.Render("◆ njust-cli")+dimStyle.Render("  首次使用引导"), m.width),
		center(strings.Join(dots, " "), m.width),
		"",
	)
	pad := maxInt(0, (m.width-cardWidth)/2)
	for _, line := range strings.Split(simpleBox(title, body, cardWidth), "\n") {
		lines = append(lines, strings.Repeat(" ", pad)+line)
	}
	hint := "Esc 跳过引导 · q 退出"
	if step == 3 {
		hint = "Enter 查看课表 · Esc 进入主界面 · q 退出"
	}
	lines = append(lines, "", center(dimStyle.Render(hint), m.width))
	top := maxInt(0, (m.height-len(lines))/2)
	if top > 0 {
		lines = append(make([]string, top), lines...)
	}
	if len(lines) > m.height {
		lines = lines[:m.height]
	}
	return strings.Join(lines, "\n")
}

// updateWizard 处理向导按键（登录/单处登录仍由通用分支处理）。
func (m *Model) updateWizard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch strings.ToLower(msg.String()) {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.wizard = 0
		m.login = nil
		m.status = "已跳过新手引导"
		return m, nil
	}
	switch m.wizard {
	case 1:
		if m.login == nil {
			switch strings.ToLower(msg.String()) {
			case "l", "enter":
				return m.startLogin()
			}
		}
	case 2:
		switch strings.ToLower(msg.String()) {
		case "s":
			return m.startSync()
		case "enter":
			m.wizard = 0
			m.page = PageWeek
			m.offset = 0
		}
	case 3:
		if msg.String() == "enter" {
			m.wizard = 0
			m.page = PageWeek
			m.offset = 0
			m.status = "欢迎使用 njust-cli · 按 ? 查看快捷键"
		}
	}
	return m, nil
}
