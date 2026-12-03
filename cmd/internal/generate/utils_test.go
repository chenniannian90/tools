package generate

import (
	"testing"

	"golang.org/x/tools/go/packages"
)

// 标准库 vendor 包的 ID 带 vendor/ 前缀,导入路径却和模块里的同名包相同。
// packagesx 按导入路径去重会把它当成已收集而漏掉,之后按路径查包得到 nil。
func TestAllPackagesByIDKeepsSamePathPackages(t *testing.T) {
	vendored := &packages.Package{ID: "vendor/golang.org/x/text/secure/bidirule", PkgPath: "vendor/golang.org/x/text/secure/bidirule"}
	module := &packages.Package{
		ID: "golang.org/x/text/secure/bidirule", PkgPath: "golang.org/x/text/secure/bidirule",
		Imports: map[string]*packages.Package{"golang.org/x/text/secure/bidirule": vendored},
	}

	list := allPackagesByID(module)

	var ids []string
	for _, p := range list {
		ids = append(ids, p.ID)
	}
	want := []string{"golang.org/x/text/secure/bidirule", "vendor/golang.org/x/text/secure/bidirule"}
	if len(ids) != len(want) || ids[0] != want[0] || ids[1] != want[1] {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}

// 依赖成环时不死循环,每个包只出现一次
func TestAllPackagesByIDCycle(t *testing.T) {
	a := &packages.Package{ID: "a"}
	b := &packages.Package{ID: "b", Imports: map[string]*packages.Package{"a": a}}
	a.Imports = map[string]*packages.Package{"b": b}
	if n := len(allPackagesByID(a)); n != 2 {
		t.Fatalf("len = %d, want 2", n)
	}
}
