package githooks

import (
	"fmt"
	"strings"
)

// git 自动生成的提交信息,直接放行
var autoPrefixes = []string{"Merge ", "Revert ", "fixup! ", "squash! ", "amend! "}

// CheckCommitMsg 只拦明显不合格的提交信息,不强制哪种风格:
// 首行为空、首行只有一个词、首行以 WIP 开头。以 # 开头的行是 git 的注释,不算正文。
func CheckCommitMsg(commitMsg string) error {
	header := ""
	for _, line := range strings.Split(commitMsg, "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		header = strings.TrimSpace(line)
		break
	}
	if header == "" {
		return fmt.Errorf("提交信息首行为空")
	}
	for _, p := range autoPrefixes {
		if strings.HasPrefix(header, p) {
			return nil
		}
	}
	if strings.HasPrefix(strings.ToUpper(header), "WIP") {
		return fmt.Errorf("提交信息以 WIP 开头,未完成的改动请不要提交: %q", header)
	}
	if len(strings.Fields(header)) < 2 && len([]rune(header)) < 8 {
		return fmt.Errorf("提交信息首行太短,请写清楚改了什么: %q", header)
	}
	return nil
}
