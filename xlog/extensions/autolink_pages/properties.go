package autolink_pages

import (
	"fmt"

	"github.com/emad-elsaid/xlog"
)

type Prop struct {
	NameVal string
	Val     []xlog.Page
}

func (p Prop) Name() string { return p.NameVal }
func (p Prop) Value() any   { return p.Val }
func (p Prop) Icon() string { return "" }
func properties(p xlog.Page) []xlog.Property {
	props := []xlog.Property{}
	switch t := p.(type) {
		default:
			fmt.Printf("Type error in hashtags/properties.go. Type: %T", t)
		case xlog.DynamicPage:
		case xlog.Page:
			props = append(props, Prop{
				NameVal: "backlinks",
				Val:     Backlinks(p),
			})
	}
	return props
}
