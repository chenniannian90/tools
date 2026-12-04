package githooks

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestCheckAuthorEmail(t *testing.T) {
	t.Run("默认只放行 denglin.ai", func(t *testing.T) {
		NewWithT(t).Expect(CheckAuthorEmail("niannian.chen@denglin.ai", nil)).To(BeNil())
		NewWithT(t).Expect(CheckAuthorEmail("niannian.chen@denglinai.com", nil)).NotTo(BeNil())
		NewWithT(t).Expect(CheckAuthorEmail("xxx@qq.com", nil)).NotTo(BeNil())
	})
	t.Run("域名不区分大小写", func(t *testing.T) {
		NewWithT(t).Expect(CheckAuthorEmail("A@Denglin.AI", nil)).To(BeNil())
	})
	t.Run("项目配置覆盖默认", func(t *testing.T) {
		NewWithT(t).Expect(CheckAuthorEmail("a@example.com", []string{"example.com"})).To(BeNil())
		NewWithT(t).Expect(CheckAuthorEmail("a@denglin.ai", []string{"example.com"})).NotTo(BeNil())
	})
	t.Run("格式不对", func(t *testing.T) {
		for _, e := range []string{"", "nobody", "a@", "@denglin.ai", "a@b@denglin.ai"} {
			NewWithT(t).Expect(CheckAuthorEmail(e, nil)).NotTo(BeNil(), e)
		}
	})
}
