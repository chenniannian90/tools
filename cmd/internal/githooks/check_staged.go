package githooks

import (
	"fmt"
	"regexp"
	"strings"
)

// CheckNoDocs 暂存区里不能有仓库根目录 docs/ 下的文件
func CheckNoDocs(files []string) error {
	var hit []string
	for _, f := range files {
		if strings.HasPrefix(f, "docs/") {
			hit = append(hit, f)
		}
	}
	if len(hit) == 0 {
		return nil
	}
	return fmt.Errorf("docs/ 下的文件不提交:\n  %s\n请用 `git restore --staged docs/` 移出暂存区", strings.Join(hit, "\n  "))
}

// 疑似密钥:只认值里带真实内容的写法;变量名、空值、${VAR}、file:// 引用不算
var secretRules = []struct {
	name string
	re   *regexp.Regexp
}{
	{"API key(sk-)", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{"私钥", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"AWS Access Key", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"GitHub token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{30,}`)},
	// 密码:配置写法 KEY=值 / KEY: 值;Go 的 := 只在右边是字符串字面量时才算
	{"密码", regexp.MustCompile(`(?i)\b[A-Z_]*passw(or)?d[A-Z_]*\s*(?::=\s*"([^"$]+)"|[:=](?:\s*["']?)([^\s"'$=(][^\s"']*))`)},
}

// CheckSecrets 扫 `git diff --cached` 里新增的行;报错只给文件和规则,不回显密钥本身
func CheckSecrets(diff string) error {
	file := ""
	var hits []string
	for _, line := range strings.Split(diff, "\n") {
		if strings.HasPrefix(line, "+++ ") {
			file = strings.TrimPrefix(line, "+++ ")
			continue
		}
		if !strings.HasPrefix(line, "+") {
			continue
		}
		added := line[1:]
		for _, r := range secretRules {
			m := r.re.FindStringSubmatch(added)
			if m == nil {
				continue
			}
			if r.name == "密码" && !looksLikeSecretValue(m[2]+m[3]) {
				continue
			}
			hits = append(hits, fmt.Sprintf("%s: %s", file, r.name))
			break
		}
	}
	if len(hits) == 0 {
		return nil
	}
	return fmt.Errorf("暂存内容里有疑似密钥,请改为从环境变量或文件读取:\n  %s", strings.Join(hits, "\n  "))
}

// 密码值:排除 file:// 引用、函数调用、类型名之类的非字面量
func looksLikeSecretValue(v string) bool {
	if v == "" || strings.HasPrefix(v, "file://") || strings.ContainsAny(v, "()") {
		return false
	}
	return true
}
