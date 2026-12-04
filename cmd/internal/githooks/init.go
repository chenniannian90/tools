package githooks

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// resolveGitRootOrEmpty 向上找含 .git 目录的仓库根;找不到返回空串
func resolveGitRootOrEmpty(dir string) string {
	dir, _ = filepath.Abs(dir)
	for {
		if st, err := os.Stat(filepath.Join(dir, ".git")); err == nil && st.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Hooks 安装的钩子:只装实现了检查的两个
var Hooks = []string{"pre-commit", "commit-msg"}

const marker = "# installed by `tools hook init`"

func hookScript(name string) []byte {
	return []byte("#!/bin/sh\n" + marker + "\nexec tools hook run " + name + " \"$@\"\n")
}

// Init 给当前目录所在的仓库安装钩子
func Init() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root := resolveGitRootOrEmpty(cwd)
	if root == "" {
		return fmt.Errorf("%s 不在 git 仓库里", cwd)
	}
	return InitAt(root)
}

// InitAt 给 root 仓库安装钩子;已有的非 tools 钩子不覆盖,报错让用户自己处理
func InitAt(root string) error {
	dir := filepath.Join(root, ".git", "hooks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var foreign []string
	for _, name := range Hooks {
		p := filepath.Join(dir, name)
		if b, err := os.ReadFile(p); err == nil && !bytes.Contains(b, []byte(marker)) {
			foreign = append(foreign, name)
		}
	}
	if len(foreign) > 0 {
		return fmt.Errorf("这些钩子已存在且不是 tools 安装的,没有覆盖:%s(在 %s)", strings.Join(foreign, ", "), dir)
	}
	for _, name := range Hooks {
		if err := os.WriteFile(filepath.Join(dir, name), hookScript(name), 0o755); err != nil {
			return err
		}
	}
	return nil
}
