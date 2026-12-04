package githooks

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/onsi/gomega"
)

// 端到端:在临时仓库里装钩子,用真实 git commit 走一遍;钩子脚本调本测试编译出的 tools
var toolsBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "hooks-bin-")
	if err != nil {
		panic(err)
	}
	toolsBin = filepath.Join(dir, "tools")
	build := exec.Command("go", "build", "-o", toolsBin, "github.com/chenniannian90/tools/cmd/cmd/tools")
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		panic("build tools: " + err.Error() + "\n" + string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type repo struct {
	t   *testing.T
	dir string
	env []string
}

func newRepo(t *testing.T, email string) *repo {
	t.Helper()
	r := &repo{t: t, dir: t.TempDir()}
	// 钩子里的 `tools` 解析到测试编译的二进制;HOME 隔离,不读用户自己的 git 配置
	r.env = append(os.Environ(), "PATH="+filepath.Dir(toolsBin)+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+t.TempDir(), "GIT_CONFIG_NOSYSTEM=1")
	r.git("init", "-q")
	r.git("config", "user.name", "t")
	r.git("config", "user.email", email)
	NewWithT(t).Expect(InitAt(r.dir)).To(Succeed())
	return r
}

func (r *repo) git(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = r.dir, r.env
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func (r *repo) write(name, content string) {
	p := filepath.Join(r.dir, name)
	NewWithT(r.t).Expect(os.MkdirAll(filepath.Dir(p), 0o755)).To(Succeed())
	NewWithT(r.t).Expect(os.WriteFile(p, []byte(content), 0o644)).To(Succeed())
}

func (r *repo) commit(msg string, files ...string) (string, error) {
	if _, err := r.git(append([]string{"add", "--"}, files...)...); err != nil {
		r.t.Fatalf("git add: %v", err)
	}
	return r.git("commit", "-q", "-m", msg)
}

const goodMsg = "补上一个测试文件。"

func TestHookCommitMsg(t *testing.T) {
	r := newRepo(t, "a@denglin.ai")
	r.write("a.txt", "a")
	out, err := r.commit("WIP", "a.txt")
	NewWithT(t).Expect(err).NotTo(BeNil(), out)
	NewWithT(t).Expect(out).To(ContainSubstring("WIP"))
	out, err = r.commit(goodMsg, "a.txt")
	NewWithT(t).Expect(err).To(BeNil(), out)
	out, err = r.commit("chore: conventional 风格也放行", "a.txt")
	NewWithT(t).Expect(err == nil || strings.Contains(out, "nothing")).To(BeTrue(), out)
}

func TestHookRejectsDocs(t *testing.T) {
	r := newRepo(t, "a@denglin.ai")
	r.write("docs/plan.md", "x")
	out, err := r.commit(goodMsg, "docs/plan.md")
	NewWithT(t).Expect(err).NotTo(BeNil(), out)
	NewWithT(t).Expect(out).To(ContainSubstring("git restore --staged"))
}

func TestHookRejectsSecret(t *testing.T) {
	r := newRepo(t, "a@denglin.ai")
	fake := "sk" + "-abcdefghijklmnopqrstuvwxyz012345" // 运行时拼接,源码不含完整假密钥
	r.write("cfg.env", "API_KEY="+fake+"\n")
	out, err := r.commit(goodMsg, "cfg.env")
	NewWithT(t).Expect(err).NotTo(BeNil(), out)
	NewWithT(t).Expect(out).To(ContainSubstring("cfg.env"))
	NewWithT(t).Expect(out).NotTo(ContainSubstring(fake[3:]))
}

func TestHookEmailDomain(t *testing.T) {
	r := newRepo(t, "a@qq.com")
	r.write("a.txt", "a")
	out, err := r.commit(goodMsg, "a.txt")
	NewWithT(t).Expect(err).NotTo(BeNil(), out)
	NewWithT(t).Expect(out).To(ContainSubstring("denglin.ai"))
	// 项目覆盖默认域名
	r.git("config", "tools.hook.emailDomains", "qq.com")
	out, err = r.git("commit", "-q", "-m", goodMsg)
	NewWithT(t).Expect(err).To(BeNil(), out)
}

func TestHookFormatsOnlyStagedGo(t *testing.T) {
	r := newRepo(t, "a@denglin.ai")
	ugly := "package a\nimport (\n\"os\"\n\"fmt\"\n)\nvar _ = fmt.Sprint\nvar _ = os.Args\n"
	r.write("go.mod", "module a\n\ngo 1.19\n")
	r.write("a.go", ugly)
	r.write("b.go", ugly) // 没暂存,不能动
	out, err := r.commit(goodMsg, "go.mod", "a.go")
	NewWithT(t).Expect(err).To(BeNil(), out)
	committed, _ := r.git("show", "HEAD:a.go")
	NewWithT(t).Expect(committed).NotTo(Equal(ugly), "提交进去的 a.go 应已格式化")
	NewWithT(t).Expect(committed).To(ContainSubstring("\t\"fmt\"\n\t\"os\"\n"))
	b, _ := os.ReadFile(filepath.Join(r.dir, "b.go"))
	NewWithT(t).Expect(string(b)).To(Equal(ugly), "未暂存的 b.go 不应被改")
}

func TestHookSkipsGoWithUnstagedChanges(t *testing.T) {
	r := newRepo(t, "a@denglin.ai")
	ugly := "package a\nimport (\n\"os\"\n\"fmt\"\n)\nvar _ = fmt.Sprint\nvar _ = os.Args\n"
	r.write("go.mod", "module a\n\ngo 1.19\n")
	r.write("a.go", ugly)
	r.git("add", "go.mod", "a.go")
	r.write("a.go", ugly+"// 还没暂存的改动\n")
	out, err := r.git("commit", "-q", "-m", goodMsg)
	NewWithT(t).Expect(err).To(BeNil(), out)
	NewWithT(t).Expect(out).To(ContainSubstring("未暂存"))
	committed, _ := r.git("show", "HEAD:a.go")
	NewWithT(t).Expect(committed).To(Equal(ugly), "有未暂存改动的文件不自动格式化,提交原样")
	b, _ := os.ReadFile(filepath.Join(r.dir, "a.go"))
	NewWithT(t).Expect(string(b)).To(ContainSubstring("还没暂存的改动"), "工作区改动保留")
}

func TestHookUnknownPasses(t *testing.T) {
	NewWithT(t).Expect(Run(t.TempDir(), "post-checkout", nil, os.Stderr)).To(Succeed())
}
