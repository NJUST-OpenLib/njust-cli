package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type commandSpec struct {
	name string
	desc string
	arg  bool
}

var commandSpecs = []commandSpec{
	{"/login", "登录统一身份认证", false},
	{"/sync", "同步课表/考试/成绩", false},
	{"/week", "跳到第 N 周，如 /week 8", true},
	{"/today", "回到本周/今天", false},
	{"/schedule", "打开课表页", false},
	{"/courses", "打开课程页", false},
	{"/scores", "打开成绩页", false},
	{"/exams", "打开考试页", false},
	{"/report", "打开学期报告", false},
	{"/query", "打开查询页", false},
	{"/life", "打开生活页", false},
	{"/teacher", "教师课表，如 /teacher 谢云云", true},
	{"/classroom", "空闲教室", false},
	{"/outline", "课程大纲，如 /outline 11123301", true},
	{"/mentor", "导师目录/搜索", false},
	{"/history", "校史/欢迎页", false},
	{"/export", "导出当前课表 ICS", false},
	{"/share", "生成离线分享码", false},
	{"/help", "快捷键帮助", false},
	{"/top", "滚动到顶部", false},
	{"/bottom", "滚动到底部", false},
}

func newCommandInput() textinput.Model {
	ti := textinput.New()
	ti.Placeholder = "输入 / 命令，例如 /week 8、/scores、/teacher 谢云云"
	ti.Prompt = "❯ "
	ti.CharLimit = 160
	ti.Width = 80
	return ti
}

// suggestions 返回与当前输入匹配的命令（最多 6 条）。
func (m *Model) suggestions() []commandSpec {
	text := strings.TrimSpace(m.cmdInput.Value())
	if text == "" || !strings.HasPrefix(text, "/") {
		return commandSpecs[:6]
	}
	fields := strings.Fields(text)
	prefix := fields[0]
	if len(fields) > 1 {
		// 已有参数时只保留当前命令，避免列表干扰。
		for _, spec := range commandSpecs {
			if spec.name == prefix {
				return []commandSpec{spec}
			}
		}
		return nil
	}
	var out []commandSpec
	for _, spec := range commandSpecs {
		if strings.HasPrefix(spec.name, prefix) {
			out = append(out, spec)
			if len(out) >= 6 {
				break
			}
		}
	}
	return out
}

func (m *Model) focusCommand(prefill string) (tea.Model, tea.Cmd) {
	m.cmdFocus = true
	m.cmdSel = 0
	m.cmdInput.SetValue(prefill)
	m.cmdInput.CursorEnd()
	cmd := m.cmdInput.Focus()
	return m, cmd
}

func (m *Model) blurCommand() {
	m.cmdFocus = false
	m.cmdInput.Blur()
	m.cmdInput.SetValue("")
	m.cmdSel = 0
}

func (m *Model) updateCommand(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	suggestions := m.suggestions()
	switch msg.String() {
	case "q", "ctrl+c":
		if m.cmdInput.Value() == "" {
			return m, tea.Quit
		}
	case "esc":
		m.blurCommand()
		return m, nil
	case "enter":
		text := strings.TrimSpace(m.cmdInput.Value())
		m.blurCommand()
		if text == "" {
			return m, nil
		}
		return m.executeCommand(text)
	case "tab":
		if len(suggestions) > 0 {
			spec := suggestions[clampIndex(m.cmdSel, len(suggestions))]
			value := spec.name
			if spec.arg {
				value += " "
			}
			m.cmdInput.SetValue(value)
			m.cmdInput.CursorEnd()
			return m, nil
		}
	case "up", "shift+tab":
		if len(suggestions) > 0 {
			m.cmdSel = (m.cmdSel + len(suggestions) - 1) % len(suggestions)
			return m, nil
		}
	case "down":
		if len(suggestions) > 0 {
			m.cmdSel = (m.cmdSel + 1) % len(suggestions)
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.cmdInput, cmd = m.cmdInput.Update(msg)
	if m.cmdSel >= len(m.suggestions()) {
		m.cmdSel = 0
	}
	return m, cmd
}

func (m *Model) executeCommand(text string) (tea.Model, tea.Cmd) {
	text = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), ":"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "/"))
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return m, nil
	}
	cmd := strings.TrimPrefix(strings.ToLower(fields[0]), "/")
	args := fields[1:]
	arg := strings.Join(args, " ")

	switch cmd {
	case "help", "?":
		m.helpOverlay = true
		m.offset = 0
	case "login", "l":
		return m.startLogin()
	case "sync", "s":
		return m.startSync()
	case "week", "w":
		if len(args) > 0 {
			if n, err := strconv.Atoi(args[0]); err == nil && n > 0 {
				m.week = n
			}
		}
		m.page = PageWeek
		m.offset = 0
		m.status = fmt.Sprintf("已跳到第 %d 周", m.week)
	case "today", "t":
		m.week = m.currentWeek()
		m.page = PageWeek
		m.offset = 0
		m.status = "已回到本周"
	case "schedule", "courses", "course":
		m.page = PageWeek
		if cmd == "courses" || cmd == "course" {
			m.page = PageCourses
		}
		m.offset = 0
	case "scores", "score":
		m.page = PageScores
		m.offset = 0
	case "exams", "exam":
		m.page = PageExams
		m.offset = 0
	case "report":
		m.page = PageReport
		m.offset = 0
	case "query":
		m.page = PageQuery
		m.offset = 0
	case "life":
		m.page = PageLife
		m.offset = 0
	case "teacher":
		if arg == "" {
			return m.openPrompt("teacher")
		}
		m.page = PageQuery
		return m.runNow(PageQuery, "teacher", arg)
	case "classroom":
		m.page = PageQuery
		return m.runNow(PageQuery, "classroom", "")
	case "outline":
		if arg == "" {
			return m.openPrompt("outline")
		}
		m.page = PageQuery
		return m.runNow(PageQuery, "outline", arg)
	case "mentor":
		m.page = PageQuery
		return m.runNow(PageQuery, "mentor", "")
	case "history", "welcome":
		return m.openWelcome()
	case "export", "ics":
		return m.exportICS()
	case "share":
		return m.shareSnapshot()
	case "top":
		m.offset = 0
	case "bottom":
		m.clampOffset()
		lines := m.pageLines()
		m.offset = maxInt(0, len(lines)-m.contentHeight())
	default:
		// 支持中文短句：课表/成绩/考试/报告/登录/同步/导师/校史。
		switch cmd {
		case "课表":
			m.page = PageWeek
		case "成绩":
			m.page = PageScores
		case "考试":
			m.page = PageExams
		case "报告":
			m.page = PageReport
		case "登录":
			return m.startLogin()
		case "同步":
			return m.startSync()
		case "导师":
			m.page = PageQuery
			return m.runNow(PageQuery, "mentor", "")
		case "校史":
			return m.openWelcome()
		default:
			m.errText = "未识别命令：" + text + "（按 ? 查看帮助）"
			return m, nil
		}
		m.offset = 0
	}
	return m, nil
}

func (m *Model) commandLine(width int) string {
	switch {
	case m.login != nil:
		return dimStyle.Render("  登录中：Tab 切换字段 · Enter 提交 · Esc 取消")
	case m.pendingSingle != "":
		return dimStyle.Render("  按 y 继续登录 · n 取消")
	case m.prompt != nil:
		return dimStyle.Render("  输入后 Enter 查询 · Esc 取消")
	case m.helpOverlay:
		return dimStyle.Render("  按 ? 或 esc 关闭帮助")
	}
	m.cmdInput.Width = maxInt(20, width-6)
	if m.cmdFocus {
		return "  " + m.cmdInput.View()
	}
	return dimStyle.Render("  ❯ 按 / 输入命令，或按 ? 查看快捷键")
}

func (m *Model) suggestionLine() string {
	if m.login != nil || m.pendingSingle != "" || m.prompt != nil || m.helpOverlay {
		return m.contextHints()
	}
	if !m.cmdFocus {
		return m.contextHints()
	}
	suggestions := m.suggestions()
	if len(suggestions) == 0 {
		return dimStyle.Render("  Enter 执行 · Esc 取消")
	}
	var parts []string
	for i, spec := range suggestions {
		label := spec.name
		if spec.arg {
			label += " …"
		}
		if i == clampIndex(m.cmdSel, len(suggestions)) {
			parts = append(parts, activeTab.Render(label))
		} else {
			parts = append(parts, spec.name)
		}
	}
	return dimStyle.Render("  ") + strings.Join(parts, "  ") + dimStyle.Render("   Tab 补全 · Enter 执行 · Esc 取消")
}

func clampIndex(index, length int) int {
	if length <= 0 {
		return 0
	}
	if index < 0 || index >= length {
		return 0
	}
	return index
}
