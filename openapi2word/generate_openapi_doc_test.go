package openapi2word

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// 用仓库内的 testdata/openapi.json,不依赖外网
const fixturePaths = 9

func load(t *testing.T, u *url.URL) *GenerateOpenAPIDoc {
	t.Helper()
	gen := NewGenerateOpenAPIDoc("demo", u, 3)
	gen.Load()
	require.Len(t, gen.openAPI.Paths.Paths, fixturePaths)
	return gen
}

// 写 docx 需要 unioffice 商业 license(校验要连 cloud.unidoc.io);没配时只跳过写出这一步
func saveDocx(t *testing.T, gen *GenerateOpenAPIDoc) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "demo.docx")
	err := gen.GenerateClientOpenAPIDoc(out)
	if err != nil && strings.Contains(err.Error(), "license required") {
		t.Skip("unioffice 需要商业 license,未配置 UNIDOC_LICENSE_API_KEY,跳过写 docx")
	}
	require.NoError(t, err)
	st, err := os.Stat(out)
	require.NoError(t, err)
	require.Greater(t, st.Size(), int64(1000), "docx 不应为空")
}

func TestOpenApi_LoadFromURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/demo", r.URL.Path)
		http.ServeFile(w, r, "testdata/openapi.json")
	}))
	defer srv.Close()
	u, err := url.Parse(srv.URL + "/demo")
	require.NoError(t, err)
	load(t, u)
}

func TestOpenApi_LoadFromFile(t *testing.T) {
	abs, err := filepath.Abs("testdata/openapi.json")
	require.NoError(t, err)
	load(t, &url.URL{Scheme: "file", Path: abs})
}

func TestOpenApi_LoadWithoutURLPanics(t *testing.T) {
	require.Panics(t, func() { NewGenerateOpenAPIDoc("demo", nil, 3).Load() })
}

func TestOpenApi_GenerateDoc(t *testing.T) {
	abs, err := filepath.Abs("testdata/openapi.json")
	require.NoError(t, err)
	saveDocx(t, load(t, &url.URL{Scheme: "file", Path: abs}))
}
