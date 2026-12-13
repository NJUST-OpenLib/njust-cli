package tui

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"
)

// View 实现 tea.Model：顶栏 + 页签 + 带边框内容区 + 状态栏。
func (m *Model) View() string {
	if m.welcome {
		return m.welcomeView()
	}
	if m.wizard > 0 {
		return m.wizardView()
	}
	header := m.headerView()
	tabs := m.tabsView()

	title, body := m.contentTitle(), m.pageLines()
	if m.pendingSingle != "" {
		title = "登录确认"
		body = []string{
			"",
			"  账号已在其他设备登录（单处登录限制）。",
			"",
			"  按 y 继续登录（会踢掉其他设备），按 n 取消。",
		}
	} else if m.login != nil {
		title = "登录教务"
		body = m.loginViewLines()
		m.offset = 0
	}
	if m.helpOverlay {
		title = "快捷键"
		body = m.helpOverlayLines()
		m.offset = 0
	}
	panel := m.contentPanel(title, body)
	footer := m.footerView()
	return strings.Join([]string{header, tabs, panel, footer}, "\n")
}

func (m *Model) contentTitle() string {
	switch m.page {
	case PageWeek:
		return fmt.Sprintf("课表 · 第 %d 周", m.week)
	case PageCourses:
		count := 0
		if m.schedule != nil {
			count = len(m.schedule.Courses)
		}
		return fmt.Sprintf("课程 · %d 门", count)
	case PageScores:
		return "成绩与 GPA"
	case PageExams:
		return "考试安排"
	case PageReport:
		return "学期报告"
	case PageQuery:
		return "查询"
	case PageLife:
		return "生活服务"
	default:
		return "帮助"
	}
}

func (m *Model) headerView() string {
	student := "未登录"
	term := "未设置学期"
	if m.opts.Config != nil {
		if m.opts.Config.StudentID != "" {
			student = m.opts.Config.StudentID
		}
		if m.opts.Config.Term != "" && m.term() == "" {
			term = m.opts.Config.Term
		}
	}
	if t := m.term(); t != "" {
		term = t
	}
	weekPart := ""
	if m.startKnown {
		weekPart = fmt.Sprintf(" · 第 %d 周", m.week)
	}
	left := brandStyle.Render("◆ njust-cli") + taglineStyle.Render("  南理工学生课表")
	right := fmt.Sprintf("%s · %s%s", student, term, weekPart)
	if runewidthWidth(right) > m.width-22 {
		right = student
	}
	gap := m.width - runewidthWidth(stripANSI(left)) - runewidthWidth(right)
	if gap < 1 {
		gap = 1
	}
	line1 := left + strings.Repeat(" ", gap) + dimStyle.Render(right)
	line2 := dimStyle.Render("tab/1-8 切换 · j/k 滚动 · [ ] 换周 · s 同步 · l 登录 · e 导出 · p 分享 · ? 帮助 · q 退出")
	return truncateLine(line1, m.width) + "\n" + truncateLine(line2, m.width)
}

func (m *Model) tabsView() string {
	var parts []string
	for i, title := range pageTitles {
		label := fmt.Sprintf("%d %s", i+1, title)
		if Page(i) == m.page {
			parts = append(parts, activeTab.Render(label))
		} else {
			parts = append(parts, inactiveTab.Render(label))
		}
	}
	return truncateLine(strings.Join(parts, ""), m.width)
}

func (m *Model) footerView() string {
	var status string
	switch {
	case m.errText != "":
		status = errStyle.Render("✗ " + m.errText)
	case m.syncing:
		status = dimStyle.Render("⏳ 同步中…")
	case m.status != "":
		status = okStyle.Render("✓ " + m.status)
	default:
		status = dimStyle.Render("就绪")
	}
	right := m.positionText()
	leftWidth := m.width - runewidthWidth(right) - 2
	line1 := barStyle.Render(padRight(" "+stripANSI(status), leftWidth) + " " + right)
	line2 := truncateLine(m.commandLine(m.width), m.width)
	line3 := truncateLine(m.suggestionLine(), m.width)
	return line1 + "\n" + line2 + "\n" + line3
}

func (m *Model) positionText() string {
	lines := m.currentLines()
	if len(lines) == 0 {
		return "0/0"
	}
	h := m.contentHeight()
	if len(lines) <= h {
		return fmt.Sprintf("%d 行 · 100%%", len(lines))
	}
	percent := 0
	if max := len(lines) - h; max > 0 {
		percent = m.offset * 100 / max
	}
	return fmt.Sprintf("%d/%d 行 · %d%%", minInt(m.offset+h, len(lines)), len(lines), percent)
}

func (m *Model) currentLines() []string {
	if m.pendingSingle != "" || m.login != nil || m.helpOverlay {
		return nil
	}
	return m.pageLines()
}

func (m *Model) contextHints() string {
	if m.helpOverlay {
		return "? 或 esc 返回 · q 退出"
	}
	switch m.page {
	case PageWeek:
		return "j/k 滚动 · [ ] 换周 · t 本周 · s 同步 · e 导出 ICS · p 分享码 · w 欢迎页"
	case PageQuery:
		return "t 教师 · c 空闲教室 · o 大纲 · b 图书馆 · m 导师 · ? 帮助"
	case PageLife:
		return "f 失物招领 · x 实验 · y 电费 · c 一卡通 · ? 帮助"
	default:
		return "j/k 滚动 · PgUp/PgDn 翻页 · ? 帮助 · w 欢迎页/校史 · q 退出"
	}
}

// innerWidth 是边框内部的可用宽度。
func (m *Model) innerWidth() int {
	w := m.width - 2
	if w < 20 {
		w = 20
	}
	return w
}

// contentPanel 绘制带标题的圆角边框面板。
func (m *Model) contentPanel(title string, body []string) string {
	inner := m.innerWidth()
	lines := m.renderContent(body)
	top := panelBorder.Render("╭") + panelTitleStyle.Render("─ "+truncateLine(title, inner-4)+" ") + panelBorder.Render(strings.Repeat("─", maxInt(1, inner-runewidthWidth(title)-3))+"╮")
	bottom := panelBorder.Render("╰" + strings.Repeat("─", inner) + "╯")
	var b strings.Builder
	b.WriteString(top)
	b.WriteString("\n")
	for _, line := range lines {
		b.WriteString(panelBorder.Render("│") + " ")
		b.WriteString(padRight(line, inner-2))
		b.WriteString(" " + panelBorder.Render("│"))
		b.WriteString("\n")
	}
	b.WriteString(bottom)
	return b.String()
}

func (m *Model) renderContent(lines []string) []string {
	h := m.contentHeight()
	if m.offset > len(lines)-1 {
		m.offset = maxInt(0, len(lines)-h)
	}
	if m.offset < 0 {
		m.offset = 0
	}
	out := make([]string, h)
	width := m.innerWidth() - 2
	if width < 10 {
		width = 10
	}
	for i := 0; i < h; i++ {
		line := ""
		if m.offset+i < len(lines) {
			line = strings.TrimRight(lines[m.offset+i], " ")
		}
		out[i] = padRight(truncateLine(line, width), width)
	}
	return out
}

func (m *Model) helpOverlayLines() []string {
	return []string{
		"",
		helpTitleStyle.Render("  导航"),
		"   tab / shift+tab   切换页面",
		"   1-8              直接跳转页面",
		"   j/k ↑/↓          滚动；PgUp/PgDn 翻页",
		"   g/G Home/End     顶部 / 底部",
		"",
		helpTitleStyle.Render("  数据与操作"),
		"   s  同步课表/考试/成绩      l  登录",
		"   r  重载本地缓存            t  回到本周",
		"   [ ] 切换周次               v  切换本地学期",
		"   e  导出当前课表 ICS         p  生成离线分享码",
		"",
		helpTitleStyle.Render("  查询 / 生活 / 其他"),
		"   查询页：t 教师  c 空闲教室  o 大纲  b 图书馆  m 导师",
		"   生活页：f 失物  x 实验  y 电费  c 一卡通",
		"   w 欢迎页/校史   ? 本帮助   q 退出",
		"",
	}
}

// 小工具：避免引入 runewidth 到每个文件。
func runewidthWidth(s string) int {
	return runewidth.StringWidth(stripANSI(s))
}
