package core

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

// Parse はベースHTMLをパースします。
// Parse parses the base HTML.
func Parse(name string, baseHTML string) (*Template, error) {
	// HTML としてパース
	// Parse as HTML
	baseroot, err := html.Parse(strings.NewReader(baseHTML))
	if err != nil {
		return nil, fmt.Errorf("failed to parse base HTML: %w", err)
	}

	// 走査
	// Traverse
	tmpData := &tmpTemplateData{
		baseroot: baseroot,
	}
	traverse(baseroot, tmpData)

	// テンプレート生成
	return newTemplate(tmpData, name)
}

type tmpTemplateData struct {
	baseroot *html.Node
	roots    []*html.Node
}

func newTemplate(tmpData *tmpTemplateData, name string) (*Template, error) {
	if len(tmpData.roots) == 0 {
		// hy-root属性がない場合、ファイル全体がテンプレート
		// If there is no hy-root attribute, the entire file is a template
		return &Template{
			Name: name,
			Root: tmpData.baseroot,
		}, nil
	} else if len(tmpData.roots) == 1 {
		// hy-root属性が1つだけある場合、その要素以下がテンプレート
		// If there is only one hy-root attribute, the element below it is the template
		return &Template{
			Name: name,
			Root: tmpData.roots[0],
		}, nil
	} else {
		// hy-root属性が複数ある場合、エラー
		// If there are multiple hy-root attributes, an error
		return nil, ErrMultipleRoot
	}
}

// traverse はノードを再帰的に走査します。
// traverse recursively traverses nodes.
func traverse(node *html.Node, templateData *tmpTemplateData) {
	// 現在のノードに対する処理
	// Process the current node

	if node.Type == html.ElementNode {
		for _, attr := range node.Attr {
			if attr.Key == "hy-root" {
				// hy-root属性がある場合、rootsに追加
				// If the hy-root attribute exists, add it to roots
				templateData.roots = append(templateData.roots, node)
			}
		}
	}

	// 再帰処理
	// Recursive processing
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		traverse(child, templateData)
	}
}

// ---------- Error ----------

var (
	ErrMultipleRoot = fmt.Errorf("multiple hy-root elements found")
)
