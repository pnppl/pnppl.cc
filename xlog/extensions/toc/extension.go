package toc

import (
	"embed"
	"html/template"
//	"fmt"

	"github.com/emad-elsaid/xlog"
//	"github.com/emad-elsaid/xlog/extensions/autolink_pages"
)

//go:embed templates
var templates embed.FS

func init() {
	xlog.RegisterExtension(Extension{})
}

type Extension struct{}

func (Extension) Name() string { return "toc" }
func (Extension) Init() {
	xlog.RegisterWidget(xlog.WidgetBeforeView, 0, tocWidget)
	xlog.RegisterTemplate(templates, "templates")
}

func tocWidget(p xlog.Page) template.HTML {
	if p == nil {
		return ""
	}

	src, doc := p.AST()
	if src == nil || doc == nil {
		return ""
	}

//	props := xlog.Properties(p)
//	backlinks := props["backlinks"].Value().([]xlog.Page)
//	related := props["related"].Value().([]xlog.Page)
	backlinks := p.Backlinks()
	hasBl := false
	if backlinks != nil && len(backlinks) > 0 {
		hasBl = true
	}
	related := p.Related()
	hasRel := false
	if related != nil && len(related) > 0 {
		hasRel = true
	}

	tree, err := Inspect(doc, src, MaxDepth(4), Compact(true), HasBacklinks(hasBl), HasRelated(hasRel)) //HasBacklinks(len(backlinks) > 0), HasRelated(len(related) > 0))
	if err != nil {
		return ""
	}

	if len(tree.Items) == 0 {
		return ""
	}

	if xlog.IsIgnoredPath(p.Name()) {
		return ""
	}

	return xlog.Partial("toc", xlog.Locals{"tree": tree})
}
