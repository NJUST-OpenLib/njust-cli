package cli

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"njust-cli/internal/out"
	"njust-cli/internal/session"
	"njust-cli/internal/tui"
)

func newTUICmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "tui",
		Aliases: []string{"ui", "guide"},
		Short:   "全屏交互界面（课表/成绩/考试/报告）",
		Long: "打开全屏仪表盘：tab 或 1-6 切换页面，j/k 滚动，[ ] 换周，s 同步，l 登录，q 退出。\n" +
			"无 TTY 环境可用 --dump 输出一帧纯文本界面。",
		RunE: runTUI,
	}
	cmd.Flags().Int("week", 0, "初始周次（默认当前周）")
	cmd.Flags().String("term", "", "指定要显示的学期缓存（默认配置学期/最近一份）")
	cmd.Flags().String("start-date", "", "第 1 周周一（YYYY-MM-DD）")
	cmd.Flags().Bool("dump", false, "只输出一帧纯文本界面后退出（用于脚本/测试）")
	cmd.Flags().Bool("no-welcome", false, "启动时直接进入课表，不显示欢迎/校史页")
	cmd.Flags().Bool("welcome", false, "--dump 时输出欢迎页（预览校史卡片）")
	cmd.Flags().String("page", "week", "dump 时的页面：week/courses/scores/exams/report/help")
	cmd.Flags().Int("width", 120, "dump 宽度")
	cmd.Flags().Int("height", 34, "dump 高度")
	return cmd
}

func runTUI(cmd *cobra.Command, args []string) error {
	weekNo, _ := cmd.Flags().GetInt("week")
	term, _ := cmd.Flags().GetString("term")
	startDate, _ := cmd.Flags().GetString("start-date")
	dump, _ := cmd.Flags().GetBool("dump")
	noWelcome, _ := cmd.Flags().GetBool("no-welcome")
	forceWelcome, _ := cmd.Flags().GetBool("welcome")
	pageName, _ := cmd.Flags().GetString("page")
	width, _ := cmd.Flags().GetInt("width")
	height, _ := cmd.Flags().GetInt("height")

	model := tui.New(tui.Options{
		Paths:     app.Paths,
		Config:    app.Config,
		Week:      weekNo,
		Term:      term,
		StartDate: startDate,
		Welcome:   forceWelcome || (!dump && !noWelcome),
		FirstRun:  !dump && firstRunNeeded(),
	})
	if dump {
		if forceWelcome {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			model.LoadHistory(ctx)
			cancel()
		}
		if !forceWelcome && !model.SetPage(pageName) {
			return out.Usage("未知页面：%s（可选 week/courses/scores/exams/report/query/life/help）", pageName)
		}
		fmt.Fprint(out.Stdout, model.Dump(width, height))
		return nil
	}
	program := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := program.Run(); err != nil {
		return out.Wrap(out.ExitSoftware, "TUI_FAILED", err, "全屏界面启动失败：%v", err)
	}
	return nil
}

// runInteractiveTUI 启动交互式全屏界面（供 tui 子命令与无参数入口复用）。
func runInteractiveTUI(week int, term, startDate string, welcome bool) error {
	model := tui.New(tui.Options{
		Paths:     app.Paths,
		Config:    app.Config,
		Week:      week,
		Term:      term,
		StartDate: startDate,
		Welcome:   welcome,
		FirstRun:  firstRunNeeded(),
	})
	program := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := program.Run(); err != nil {
		return out.Wrap(out.ExitSoftware, "TUI_FAILED", err, "全屏界面启动失败：%v", err)
	}
	return nil
}

// firstRunNeeded 判断是否首次使用：没有本地登录会话，也没有已保存学号。
func firstRunNeeded() bool {
	if app.Config != nil && app.Config.StudentID != "" {
		return false
	}
	if app.Paths == nil {
		return true
	}
	sess, err := session.Load(app.Paths.SessionPath())
	return err != nil || len(sess.Cookies) == 0
}
