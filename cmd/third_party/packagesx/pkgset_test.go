package packagesx

import (
	"testing"

	"golang.org/x/tools/go/packages"
)

// 标准库 vendor 的包 ID 带 vendor/ 前缀,导入路径却与模块里的同名包相同
// (如 vendor/golang.org/x/text/secure/bidirule 与 golang.org/x/text/secure/bidirule)。
// 去重必须按包 ID,否则两者撞键,其中一个随 map 遍历顺序被漏掉,
// 之后按 ID 查包得到 nil,生成器空指针崩溃。
func TestPkgSetKeepsVendoredStdlibCopy(t *testing.T) {
	vendored := &packages.Package{ID: "vendor/golang.org/x/text/secure/bidirule", PkgPath: "vendor/golang.org/x/text/secure/bidirule"}
	module := &packages.Package{ID: "golang.org/x/text/secure/bidirule", PkgPath: "golang.org/x/text/secure/bidirule"}
	// net/http(标准库)经 vendor 导入;业务包直接导入模块版本:两处 Imports 的键都是同一个导入路径
	nethttp := &packages.Package{ID: "net/http", PkgPath: "net/http", Imports: map[string]*packages.Package{"golang.org/x/text/secure/bidirule": vendored}}
	app := &packages.Package{ID: "app", PkgPath: "app", Imports: map[string]*packages.Package{"golang.org/x/text/secure/bidirule": module}}
	root := &packages.Package{ID: "root", PkgPath: "root", Imports: map[string]*packages.Package{"app": app, "net/http": nethttp}}

	// map 遍历顺序随机:多跑几次,任何一次漏掉都算失败
	for i := 0; i < 200; i++ {
		p := NewPackage(root)
		if p.Pkg("vendor/golang.org/x/text/secure/bidirule") == nil {
			t.Fatalf("第 %d 次:标准库 vendor 的包被漏掉", i)
		}
		if p.Pkg("golang.org/x/text/secure/bidirule") == nil {
			t.Fatalf("第 %d 次:模块里的同名包被漏掉", i)
		}
	}
}
