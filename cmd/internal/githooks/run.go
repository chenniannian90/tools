package githooks

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/go-courier/codegen/formatx"
)

// Run 按钩子名执行对应检查;没实现检查的钩子直接放行
func Run(dir, hook string, args []string, stderr io.Writer) error {
	switch hook {
	case "commit-msg":
		if len(args) == 0 {
			return fmt.Errorf("commit-msg 缺少提交信息文件参数")
		}
		b, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		return CheckCommitMsg(string(b))
	case "pre-commit":
		return PreCommit(dir, stderr)
	}
	return nil
}

// PreCommit 依次:拦 docs/、拦疑似密钥、查作者邮箱、格式化暂存的 Go 文件
func PreCommit(dir string, stderr io.Writer) error {
	staged, err := git(dir, "diff", "--cached", "--name-only", "--diff-filter=ACMR", "-z")
	if err != nil {
		return err
	}
	var files []string
	for _, f := range strings.Split(staged, "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	if err := CheckNoDocs(files); err != nil {
		return err
	}
	diff, err := git(dir, "diff", "--cached", "--no-color", "-U0", "--diff-filter=ACMR")
	if err != nil {
		return err
	}
	if err := CheckSecrets(diff); err != nil {
		return err
	}
	email, _ := git(dir, "config", "--get", "user.email")
	domains, _ := git(dir, "config", "--get", "tools.hook.emailDomains")
	if err := CheckAuthorEmail(strings.TrimSpace(email), splitList(domains)); err != nil {
		return err
	}
	return formatStagedGo(dir, files, stderr)
}

// formatStagedGo 只格式化暂存的 .go 文件;文件同时有未暂存的改动时不动它,避免把半成品带进提交
func formatStagedGo(dir string, files []string, stderr io.Writer) error {
	unstaged, err := git(dir, "diff", "--name-only", "-z")
	if err != nil {
		return err
	}
	dirty := map[string]bool{}
	for _, f := range strings.Split(unstaged, "\x00") {
		dirty[f] = true
	}
	for _, f := range files {
		if path.Ext(f) != ".go" || strings.Contains(f, "/vendor/") || strings.HasPrefix(f, "vendor/") {
			continue
		}
		p := path.Join(dir, f)
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out, err := formatx.Format(p, src, formatx.SortImportsProcess)
		if err != nil {
			return fmt.Errorf("格式化 %s 失败: %v", f, err)
		}
		if bytes.Equal(out, src) {
			continue
		}
		if dirty[f] {
			fmt.Fprintf(stderr, "提示: %s 有未暂存的改动,没有自动格式化,请手动跑 tools fmt\n", f)
			continue
		}
		st, err := os.Stat(p)
		if err != nil {
			return err
		}
		if err := os.WriteFile(p, out, st.Mode()); err != nil {
			return err
		}
		if _, err := git(dir, "add", "--", f); err != nil {
			return err
		}
		fmt.Fprintf(stderr, "已格式化 %s\n", f)
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		if len(args) > 0 && args[0] == "config" {
			return "", err // 没配置时 git config --get 退出码 1,由调用方当空值处理
		}
		return "", fmt.Errorf("git %s: %v %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}
