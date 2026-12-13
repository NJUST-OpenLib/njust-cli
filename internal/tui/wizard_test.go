package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCommandBarAndExecute(t *testing.T) {
	m := newTestModel(t)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	m = updated.(*Model)
	if !m.cmdFocus {
		t.Fatal("/ 应聚焦命令栏")
	}
	if frame := m.Dump(110, 30); !strings.Contains(frame, "/week") {
		t.Fatalf("命令建议缺失:\n%s", frame)
	}
	for _, r := range "week 4" {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(*Model)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(*Model)
	if m.cmdFocus {
		t.Fatal("执行后应退出命令栏")
	}
	if m.page != PageWeek || m.week != 4 {
		t.Fatalf("page=%v week=%d", m.page, m.week)
	}
}

func TestCommandTabCompletes(t *testing.T) {
	m := newTestModel(t)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	m = updated.(*Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(*Model)
	if !strings.HasPrefix(m.cmdInput.Value(), "/login") {
		t.Fatalf("Tab 补全值 = %q", m.cmdInput.Value())
	}
}

func TestWizardViews(t *testing.T) {
	m := newTestModel(t)
	m.wizard = 1
	updated, _ := m.startLogin()
	m = updated.(*Model)
	frame := m.Dump(110, 30)
	for _, want := range []string{"首次使用引导", "1/3", "学号", "密码"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("wizard step1 missing %q:\n%s", want, frame)
		}
	}

	m.login = nil
	m.wizard = 3
	frame = m.Dump(110, 30)
	for _, want := range []string{"3/3", "登录并同步完成", "按 Enter 查看本周课表"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("wizard step3 missing %q:\n%s", want, frame)
		}
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(*Model)
	if m.wizard != 0 || m.page != PageWeek {
		t.Fatalf("wizard not finished: wizard=%d page=%v", m.wizard, m.page)
	}
}

func TestWizardSkip(t *testing.T) {
	m := newTestModel(t)
	m.wizard = 1
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(*Model)
	if m.wizard != 0 {
		t.Fatal("Esc 应跳过引导")
	}
}
