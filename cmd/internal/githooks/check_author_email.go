package githooks

import (
	"fmt"
	"strings"
)

// DefaultEmailDomains 默认允许的作者邮箱域名;项目可用 `git config tools.hook.emailDomains a.com,b.com` 覆盖
var DefaultEmailDomains = []string{"denglin.ai"}

// CheckAuthorEmail 作者邮箱域名必须在允许列表里;allowed 为空时用 DefaultEmailDomains
func CheckAuthorEmail(email string, allowed []string) error {
	if len(allowed) == 0 {
		allowed = DefaultEmailDomains
	}
	email = strings.TrimSpace(email)
	parts := strings.Split(email, "@")
	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		for _, d := range allowed {
			if strings.EqualFold(parts[1], strings.TrimSpace(d)) {
				return nil
			}
		}
	}
	return fmt.Errorf("作者邮箱 %q 不在允许的域名 %v 里,请用 `git config user.email <邮箱>` 设置", email, allowed)
}
