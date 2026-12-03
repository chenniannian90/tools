module github.com/chenniannian90/tools/cmd

go 1.19

require (
	github.com/davecgh/go-spew v1.1.1
	github.com/fatih/color v1.15.0
	github.com/go-courier/codegen v1.1.2
	github.com/go-courier/enumeration v1.3.1
	github.com/go-courier/httptransport v1.20.2
	github.com/go-courier/logr v0.0.2
	github.com/go-courier/packagesx v1.0.2
	github.com/go-courier/sqlx/v2 v2.23.13
	github.com/go-courier/statuserror v1.2.0
	github.com/go-courier/validator v1.5.4
	github.com/onsi/gomega v1.16.0
	github.com/spf13/cobra v1.7.0
)

require (
	github.com/go-courier/courier v1.4.1 // indirect
	github.com/go-courier/metax v1.3.0 // indirect
	github.com/go-courier/oas v1.2.1 // indirect
	github.com/go-courier/ptr v1.0.1 // indirect
	github.com/go-courier/reflectx v1.3.4 // indirect
	github.com/go-courier/x v0.0.10 // indirect
	github.com/google/uuid v1.3.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/julienschmidt/httprouter v1.3.0 // indirect
	github.com/kr/pretty v0.1.0 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.17 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/spf13/pflag v1.0.5 // indirect
	github.com/stretchr/testify v1.8.0 // indirect
	golang.org/x/mod v0.14.0 // indirect
	golang.org/x/net v0.20.0 // indirect
	golang.org/x/sys v0.16.0 // indirect
	golang.org/x/text v0.14.0 // indirect
	golang.org/x/tools v0.17.0 // indirect
	gopkg.in/check.v1 v1.0.0-20180628173108-788fd7840127 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
)

// packagesx v1.0.2 收集依赖时按导入路径去重,与标准库 vendor 包撞键,openapi 生成偶发空指针;
// 上游无修复版本,改用仓库内打过补丁的副本(third_party/packagesx)
replace github.com/go-courier/packagesx => ./third_party/packagesx
