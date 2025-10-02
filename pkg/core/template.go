package core

import (
	"golang.org/x/net/html"
)

type Template struct {
	Name string
	Root *html.Node
}
