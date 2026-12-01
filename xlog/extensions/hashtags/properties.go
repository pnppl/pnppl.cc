package hashtags

import (
	"fmt"
	"slices"
	"github.com/emad-elsaid/xlog"
)

type Prop struct {
	NameVal string
	Val     any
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
			hashtags := h.hashtagsFor(p)
			var tags []string
			for _, v := range(hashtags) {
				tags = append(tags, string(v.Value))
			}
			slices.Sort(tags)
			props = append(props, Prop{
				NameVal: "tags",
				Val:	tags,
			})
			/*
			props = append(props, Prop{
				NameVal: "related",
				Val:     h.RelatedPages(p),
			})
			*/
	}
	return props
}
