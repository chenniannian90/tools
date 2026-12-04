package githooks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/onsi/gomega"
)

// Init 只写指定仓库,不写当前工作目录所在的仓库
func TestInitWritesOnlyTargetRepo(t *testing.T) {
	cwd, _ := os.Getwd()
	own := filepath.Join(resolveGitRootOrEmpty(cwd), ".git", "hooks", "commit-msg")
	before, ownErr := os.ReadFile(own)

	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	NewWithT(t).Expect(InitAt(dir)).To(Succeed())

	for _, name := range []string{"pre-commit", "commit-msg"} {
		b, err := os.ReadFile(filepath.Join(dir, ".git", "hooks", name))
		NewWithT(t).Expect(err).To(BeNil(), name)
		NewWithT(t).Expect(string(b)).To(ContainSubstring("tools hook run "+name), name)
		st, _ := os.Stat(filepath.Join(dir, ".git", "hooks", name))
		NewWithT(t).Expect(st.Mode().Perm()&0o111).NotTo(BeZero(), name)
	}
	// 只装实现了检查的两个钩子,不再给每个 sample 都生成一份
	entries, _ := os.ReadDir(filepath.Join(dir, ".git", "hooks"))
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".sample") {
			NewWithT(t).Expect([]string{"pre-commit", "commit-msg"}).To(ContainElement(e.Name()))
		}
	}

	after, afterErr := os.ReadFile(own)
	NewWithT(t).Expect(afterErr == nil).To(Equal(ownErr == nil))
	NewWithT(t).Expect(string(after)).To(Equal(string(before)))
}

// 已有的非 tools 钩子不覆盖
func TestInitKeepsForeignHook(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	p := filepath.Join(dir, ".git", "hooks", "pre-commit")
	NewWithT(t).Expect(os.WriteFile(p, []byte("#!/bin/sh\necho mine\n"), 0o755)).To(Succeed())
	err := InitAt(dir)
	NewWithT(t).Expect(err).NotTo(BeNil())
	NewWithT(t).Expect(err.Error()).To(ContainSubstring("pre-commit"))
	b, _ := os.ReadFile(p)
	NewWithT(t).Expect(string(b)).To(Equal("#!/bin/sh\necho mine\n"))
}
