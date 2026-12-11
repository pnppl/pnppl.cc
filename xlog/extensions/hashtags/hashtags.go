package hashtags

import (
	"context"
	"embed"
//	"fmt"
	"html/template"
	"slices"
	"strings"
	"sync"
//	"unicode"
//	"unicode/utf8"
	"unique"
	_ "log/slog"

	. "github.com/emad-elsaid/xlog"
	"github.com/emad-elsaid/xlog/extensions/shortcode"
	"github.com/emad-elsaid/xlog/markdown/ast"
	"github.com/emad-elsaid/xlog/markdown/parser"
	"github.com/emad-elsaid/xlog/markdown/renderer"
	"github.com/emad-elsaid/xlog/markdown/text"
	"github.com/emad-elsaid/xlog/markdown/util"
	"git.sr.ht/~timetoplatypus/recfile"
)

//go:embed templates
var templates embed.FS

var h Hashtags
var tagsfile recfile.Database

func init() {
	h = Hashtags{
		pages: make(map[Page][]*Hashtag),
	}

	RegisterExtension(&h)
}

type Hashtags struct {
	pages map[Page][]*Hashtag
	mu    sync.Mutex
}

func (*Hashtags) Name() string { return "hashtags" }
func (h *Hashtags) Init() {
	Get(`/+/tags`, h.tagsHandler)
	Get(`/+/tag/{tag}`, h.tagHandler)
	RegisterWidget(WidgetAfterView, 1, h.relatedPagesHTML)
	RegisterBuildPage("/+/tags", true)
	RegisterLink(links)
	RegisterTemplate(templates, "templates")
	shortcode.RegisterShortCode("hashtag-pages", shortcode.ShortCode{Render: h.hashtagPages})
//	shortcode.RegisterShortCode("hashtag-pages-grid", shortcode.ShortCode{Render: h.hashtagPagesGrid})

	Listen(PageChanged, h.PageChanged)
	Listen(PageDeleted, h.PageDeleted)

	MarkdownConverter().Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&Hashtag{}, 0),
	))
	MarkdownConverter().Parser().AddOptions(parser.WithInlineParsers(
		util.Prioritized(&Hashtag{}, 998),
	))
	MarkdownConverter().Parser().AddOptions(parser.WithASTTransformers(
		util.Prioritized(addParents{}, 999),
	))
	GemtextConverter().Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&HashtagGemtext{}, 0),
	))

	RegisterProperty(properties)
}

func (h *Hashtags) PageChanged(p Page) error {
	delete(h.pages, p)

	return nil
}

func (h *Hashtags) PageDeleted(p Page) error {
	return h.PageChanged(p)
}

func (h *Hashtags) hashtagsFor(p Page) []*Hashtag {
	h.mu.Lock()
	defer h.mu.Unlock()

	if tags, ok := h.pages[p]; ok {
		return tags
	}

	_, tree := p.AST()
	tags := FindAllInAST[*Hashtag](tree)
	h.pages[p] = tags

	return tags
}

func (h *Hashtags) tagsHandler(r Request) Output {
	tags := map[string][]Page{}
	var lck sync.Mutex

	EachPage(r.Context(), func(a Page) {
		set := map[string]bool{}
		_, tree := a.AST()
		hashes := FindAllInAST[*Hashtag](tree)
		for _, v := range hashes {
			val := strings.ToLower(string(v.Value))

			// don't use same tag twice for same page
			if _, ok := set[val]; ok {
				continue
			}

			set[val] = true

			lck.Lock()
			if ps, ok := tags[val]; ok {
				tags[val] = append(ps, a)
			} else {
				tags[val] = []Page{a}
			}
			lck.Unlock()
		}
	})
	for tag, _ := range tags {
		tags[tag] = PageTitleSort(tags[tag])
	}

	return Render("tags", Locals{
		"page": DynamicPage{NameVal: "Hashtags"},
		"tags": tags,
	})
}

func (h *Hashtags) tagHandler(r Request) Output {
	tag := r.PathValue("tag")
	pages := h.tagPages(r.Context(), tag)
	pages = PageTitleSort(pages)
	return Render("tag", Locals{
		"page":  DynamicPage{NameVal: "#" + tag},
		"pages": pages,
	})
}

func (h *Hashtags) tagPages(ctx context.Context, hashtag string) []Page {
	uniqHandle := unique.Make(strings.ToLower(hashtag))

	return MapPage(ctx, func(p Page) Page {
		if p.Name() == Config.Index {
			return nil
		}

		tags := h.hashtagsFor(p)
		for _, t := range tags {
			if uniqHandle == t.Unique {
				return p
			}
		}

		return nil
	})
}

func (h *Hashtags) relatedPagesHTML(p Page) template.HTML {
	/*
	props := Properties(p)
	return Partial("related-hashtags-pages", Locals{
		"pages": props["related"].Value(),
	})
	*/
	return Partial("related-hashtags-pages", Locals{
		"pages": RelatedPages(p),
	})
}

func (h *Hashtags) hashtagPages(hashtag Markdown) template.HTML {
	hashtag_value := strings.Trim(string(hashtag), "# \n")
	pages := h.tagPages(context.Background(), hashtag_value)

	slices.SortFunc(pages, func(a, b Page) int {
		if modtime := b.ModTime().Compare(a.ModTime()); modtime != 0 {
			return modtime
		}

		return strings.Compare(a.Name(), b.Name())
	})

	output := Partial("hashtag-pages", Locals{"pages": pages})
	return template.HTML(output)
}
/*
func (h *Hashtags) hashtagPagesGrid(hashtag Markdown) template.HTML {
	hashtag_value := strings.Trim(string(hashtag), "# \n")
	pages := h.tagPages(context.Background(), hashtag_value)

	slices.SortFunc(pages, func(a, b Page) int {
		if modtime := b.ModTime().Compare(a.ModTime()); modtime != 0 {
			return modtime
		}

		return strings.Compare(a.Name(), b.Name())
	})

	output := Partial("hashtag-pages-grid", Locals{"pages": pages})
	return template.HTML(output)
}
*/

type addParents struct{}

func (t addParents) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	if len(tagsfile.RecordSets) == 0 {
		tagsfile = LoadRecfile("tags")
	}

	// walk it twice for dedup since i can't figure out a less bad option
	tags := make(map[string]bool)
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			for c := node.FirstChild(); c != nil; c = c.NextSibling() {
				n, ok := c.(*Hashtag)
				if ok {
					tags[string(n.Value)] = true
				}
			}
		}
		return ast.WalkContinue, nil
	})

	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		for c := node.FirstChild(); c != nil; c = c.NextSibling() {
			n, ok := c.(*Hashtag)
			if !ok {
				continue
			}

			parents, err := GetFromRec("Hashtag", "tag", "#" + string(n.Value), "implies", tagsfile)
			if err != nil || len(parents) <= 0 {
				continue
			}

			np := n.Parent()
			for i := range(parents) {
				clean := strings.ToLower(strings.Replace(parents[i], "#", "", 1))
				if tags[clean] == false {
					parent := &Hashtag{
						Value: []byte(clean),
						Unique: unique.Make(clean),
					}
					np.InsertAfter(np, n, parent)
					space := ast.NewString([]byte(" "))
					np.InsertAfter(np, n, space)
				}
			}
		}

		return ast.WalkContinue, nil
	})
}


func links(Page) []Command {
	return []Command{link{}}
}

type link struct{}

func (l link) Icon() string { return "" }
func (l link) Name() string { return "Hashtags" }
func (l link) Attrs() map[template.HTMLAttr]any {
	return map[template.HTMLAttr]any{
		"href": "/+/tags",
		"accesskey": "t",
	}
}
func (l link) Label() map[string]string {
		return map[string]string {
			"labelStart": "Hash",
			"labelAccel": "t",
			"labelEnd": "ags",
	}
}

