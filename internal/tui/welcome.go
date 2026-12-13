package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"njust-cli/internal/history"
	"njust-cli/internal/week"
)

type historyMsg struct {
	events []history.Event
	err    error
}

// fetchHistory 拉取「校史上的今天」。
func (m *Model) fetchHistory() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		events, err := history.FetchToday(ctx)
		return historyMsg{events: events, err: err}
	}
}

func (m *Model) handleHistory(msg historyMsg) (tea.Model, tea.Cmd) {
	m.historyLoading = false
	if msg.err != nil {
		m.historyErr = msg.err.Error()
		m.historyEvents = nil
		return m, nil
	}
	m.historyErr = ""
	m.historyEvents = msg.events
	return m, nil
}

// openWelcome 打开欢迎页并刷新校史。
func (m *Model) openWelcome() (tea.Model, tea.Cmd) {
	m.welcome = true
	m.historyLoading = true
	m.historyErr = ""
	m.offset = 0
	return m, m.fetchHistory()
}

// updateWelcome 处理欢迎页按键：任意键进入，r 刷新，q 退出。
func (m *Model) updateWelcome(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch strings.ToLower(msg.String()) {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "r":
		m.historyLoading = true
		m.historyErr = ""
		return m, m.fetchHistory()
	case "l":
		m.welcome = false
		return m.startLogin()
	default:
		m.welcome = false
		m.offset = 0
		if m.wizard == 1 && m.login == nil {
			return m.startLogin()
		}
		return m, nil
	}
}

// welcomeView 是启动欢迎页：ASCII logo + 校史卡片 + 按键提示。
func (m *Model) welcomeView() string {
	var lines []string
	logo := logoLines(m.width)
	styledLogo := make([]string, 0, len(logo))
	for _, line := range logo {
		styledLogo = append(styledLogo, brandStyle.Render(strings.TrimRight(line, " ")))
	}
	lines = append(lines, centerBlock(styledLogo, m.width)...)
	lines = append(lines,
		center(taglineStyle.Render("南理工学生课表 · 欢迎使用 njust-cli"), m.width),
	)
	if m.opts.Config == nil || m.opts.Config.StudentID == "" {
		lines = append(lines, center(dimStyle.Render("当前未登录 · 按 l 登录后同步课表"), m.width))
	}
	lines = append(lines, "")

	cardWidth := m.width - 4
	if cardWidth > 92 {
		cardWidth = 92
	}
	if cardWidth < 28 {
		cardWidth = maxInt(20, m.width)
	}
	card := m.historyCard(cardWidth)
	pad := maxInt(0, (m.width-cardWidth)/2)
	for _, line := range strings.Split(card, "\n") {
		lines = append(lines, strings.Repeat(" ", pad)+line)
	}
	lines = append(lines,
		"",
		center(dimStyle.Render("数据来源 history.njust.store"), m.width),
		center(keyStyle.Render("按任意键进入")+dimStyle.Render(" · ")+keyStyle.Render("l")+dimStyle.Render(" 登录 · ")+keyStyle.Render("r")+dimStyle.Render(" 刷新校史 · ")+keyStyle.Render("q")+dimStyle.Render(" 退出"), m.width),
	)

	// 垂直方向留白，让内容尽量居中；空间不足时优先保留卡片。
	top := maxInt(0, (m.height-len(lines))/2)
	if top > 0 {
		lines = append(make([]string, top), lines...)
	}
	if len(lines) > m.height {
		lines = lines[:m.height]
	}
	return strings.Join(lines, "\n")
}

func (m *Model) historyCard(width int) string {
	date := time.Now().In(week.Shanghai).Format("01-02")
	if len(m.historyEvents) > 0 && m.historyEvents[0].Date != "" {
		date = m.historyEvents[0].Date
	}
	var body []string
	switch {
	case m.historyLoading:
		body = []string{"", "  正在读取校史…", ""}
	case m.historyErr != "":
		body = []string{"", "  校史暂时不可用：" + truncateLine(m.historyErr, width-12), "  按 r 重试", ""}
	case len(m.historyEvents) == 0:
		body = []string{"", "  今天没有收录的校史条目。", ""}
	default:
		maxEvents := 3
		if m.height >= 30 {
			maxEvents = 4
		}
		for i, event := range m.historyEvents {
			if i >= maxEvents {
				break
			}
			title := strings.TrimPrefix(event.Title, fmt.Sprintf("%d年", event.Year))
			body = append(body, fmt.Sprintf("  %d年  %s", event.Year, title))
			if summary := event.Summary(maxInt(20, width-10)); summary != "" {
				body = append(body, "      "+summary)
			}
			body = append(body, "")
		}
	}
	return simpleBox("校史上的今天 · "+date, body, width)
}

// simpleBox 绘制一个带标题的圆角面板，宽度为整体宽度（含边框）。
func simpleBox(title string, body []string, width int) string {
	if width < 12 {
		width = 12
	}
	inner := width - 2
	bodyWidth := inner - 2
	title = truncateLine(title, inner-4)
	top := panelBorder.Render("╭") + panelTitleStyle.Render("─ "+title+" ") +
		panelBorder.Render(strings.Repeat("─", maxInt(1, inner-runewidthWidth(title)-3))+"╮")
	bottom := panelBorder.Render("╰" + strings.Repeat("─", inner) + "╯")
	var b strings.Builder
	b.WriteString(top)
	b.WriteString("\n")
	for _, line := range body {
		b.WriteString(panelBorder.Render("│") + " ")
		b.WriteString(padRight(line, bodyWidth))
		b.WriteString(" " + panelBorder.Render("│"))
		b.WriteString("\n")
	}
	b.WriteString(bottom)
	return b.String()
}

// LoadHistory 同步加载校史（供 --dump --welcome 预览与测试使用）。
func (m *Model) LoadHistory(ctx context.Context) {
	m.historyLoading = true
	events, err := history.FetchToday(ctx)
	m.historyLoading = false
	if err != nil {
		m.historyErr = err.Error()
		return
	}
	m.historyErr = ""
	m.historyEvents = events
}
