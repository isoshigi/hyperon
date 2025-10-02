package core_test

import (
	"strings"
	"testing"

	"github.com/isoshigi/hyperon/pkg/core"

	"github.com/stretchr/testify/assert"
	"golang.org/x/net/html"
)

func TestParse_NoHyRoot_ReturnsBaseRoot(t *testing.T) {
	htmlStr := "<p>Test</p>"

	// テンプレートとしてパース
	// Parse as a template
	tmpl, err := core.Parse("tmpl", htmlStr)
	assert.NoError(t, err)

	// HTMLとしてパース
	// Parse as HTML
	html, err := html.Parse(strings.NewReader(htmlStr))
	assert.NoError(t, err)

	assert.Equal(t, "tmpl", tmpl.Name)

	// tmplとhtmlのルートノードが同じであることを確認
	// Confirm that the root nodes of tmpl and html are the same
	assert.Equal(t, html, tmpl.Root)
}

func TestParse_SingleHyRoot_ReturnsElementNode(t *testing.T) {
	htmlStr := `<div hy-root><span>Hello</span></div>`

	// テンプレートとしてパース
	// Parse as a template
	tmpl, err := core.Parse("single", htmlStr)
	assert.NoError(t, err)

	assert.Equal(t, "single", tmpl.Name)

	// ルートノードが<div>であることを確認
	// Confirm that the root node is <div>
	assert.Equal(t, "div", tmpl.Root.Data)
}

func TestParse_MultipleHyRoot_ReturnsError(t *testing.T) {
	htmlStr := `<div hy-root></div><p hy-root></p>`

	// テンプレートとしてパース
	// Parse as a template
	tmpl, err := core.Parse("multi", htmlStr)

	// tmplがnilで、ErrMultipleRootエラーが返されることを確認
	// Confirm that tmpl is nil and ErrMultipleRoot error is returned
	assert.Nil(t, tmpl)
	assert.Equal(t, core.ErrMultipleRoot, err)
}
