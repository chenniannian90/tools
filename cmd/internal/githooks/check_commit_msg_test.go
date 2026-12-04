package githooks

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestCheckCommitMsg(t *testing.T) {
	t.Run("两种风格都放行", func(t *testing.T) {
		for _, m := range []string{
			"chore: test",
			"fix(account): [IEP-111] test",
			"生成器加载包后按包 ID 重建包列表,修掉 openapi 偶发空指针。",
			"修掉 MR !17 代码审查的问题。\n\nexport 输出路径已存在时拒绝",
		} {
			NewWithT(t).Expect(CheckCommitMsg(m)).To(BeNil(), m)
		}
	})
	t.Run("git 自动生成的放行", func(t *testing.T) {
		for _, m := range []string{
			"Merge branch 'feature/x' into 'master'",
			"Merge pull request #3 from a/b",
			"Revert \"something\"",
			"fixup! 原提交",
			"squash! 原提交",
			"amend! 原提交",
		} {
			NewWithT(t).Expect(CheckCommitMsg(m)).To(BeNil(), m)
		}
	})
	t.Run("注释行不算正文", func(t *testing.T) {
		NewWithT(t).Expect(CheckCommitMsg("# Please enter the commit message\n修掉 bug 的提交。")).To(BeNil())
		NewWithT(t).Expect(CheckCommitMsg("# only comments\n#\n")).NotTo(BeNil())
	})
	t.Run("拦明显不合格的", func(t *testing.T) {
		for _, m := range []string{"", "   ", "\n\nbody", "update", "fix", "WIP", "wip: 半成品", "WIP 还没写完"} {
			NewWithT(t).Expect(CheckCommitMsg(m)).NotTo(BeNil(), m)
		}
	})
}
