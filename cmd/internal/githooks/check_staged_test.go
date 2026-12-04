package githooks

import (
	"testing"

	. "github.com/onsi/gomega"
)

// 假密钥在运行时拼出来,源码里不出现完整的密钥字面量(否则 pre-commit 会拦下本文件)
var (
	fakeSK    = "sk" + "-abcdefghijklmnopqrstuvwxyz012345"
	fakeRSA   = "-----BEGIN RSA " + "PRIVATE KEY-----"
	fakeSSH   = "-----BEGIN OPENSSH " + "PRIVATE KEY-----"
	fakeAKIA  = "AKIA" + "ABCDEFGHIJKLMNOP"
	fakeGHP   = "ghp" + "_abcdefghijklmnopqrstuvwxyz0123456789"
	fakePwd   = "pass" + "word"
	fakeDBPwd = "DB_PASS" + "WORD"
)

func addLine(s string) string { return "+" + s }

func TestCheckNoDocs(t *testing.T) {
	NewWithT(t).Expect(CheckNoDocs([]string{"pkg/a.go", "README.md", "web/docs.ts", "pkg/docs/x.go"})).To(BeNil())
	err := CheckNoDocs([]string{"pkg/a.go", "docs/方案/x.md", "docs/局限/y.md"})
	NewWithT(t).Expect(err).NotTo(BeNil())
	NewWithT(t).Expect(err.Error()).To(ContainSubstring("docs/方案/x.md"))
	NewWithT(t).Expect(err.Error()).To(ContainSubstring("git restore --staged"))
}

func TestCheckSecrets(t *testing.T) {
	t.Run("只看新增行", func(t *testing.T) {
		diff := "diff --git a/x.go b/x.go\n--- a/x.go\n+++ b/x.go\n@@ -1,2 +1,2 @@\n-key := \"" + fakeSK + "\"\n+key := os.Getenv(\"KEY\")\n"
		NewWithT(t).Expect(CheckSecrets(diff)).To(BeNil())
	})
	t.Run("拦下疑似密钥", func(t *testing.T) {
		for _, line := range []string{
			addLine(`key := "` + fakeSK + `"`),
			addLine(fakeRSA),
			addLine(fakeSSH),
			addLine(fakePwd + "=hunter2-real"),
			addLine(fakeDBPwd + `: "s3cret"`),
			addLine(fakeAKIA),
			addLine(fakeGHP),
			addLine(fakePwd + ` := "hunter2-real"`),
		} {
			diff := "+++ b/x\n" + line + "\n"
			err := CheckSecrets(diff)
			NewWithT(t).Expect(err).NotTo(BeNil(), line)
			NewWithT(t).Expect(err.Error()).To(ContainSubstring("b/x"), line)
		}
	})
	t.Run("报错里不回显密钥本身", func(t *testing.T) {
		err := CheckSecrets("+++ b/x\n+key := \"" + fakeSK + "\"\n")
		NewWithT(t).Expect(err).NotTo(BeNil())
		NewWithT(t).Expect(err.Error()).NotTo(ContainSubstring(fakeSK[3:]))
	})
	t.Run("常见非密钥不误报", func(t *testing.T) {
		for _, line := range []string{
			addLine(fakePwd + ` := os.Getenv("PASSWORD")`),
			addLine("Pass" + "word constants.Secret `env:\",opt\"`"),
			addLine("// " + fakePwd + " 从文件读取"),
			addLine(fakePwd + "="),
			addLine(fakePwd + "=${DB_PASSWORD}"),
			addLine("\t-httpAuth." + fakePwd + "=file:///etc/vlogs-password"),
			addLine("task-abcdef"),
			addLine("sk" + "-short"),
		} {
			NewWithT(t).Expect(CheckSecrets("+++ b/x\n"+line+"\n")).To(BeNil(), line)
		}
	})
}
