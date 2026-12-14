package xlog

import (
	"context"
	"path"
	"strings"
	"slices"
	"sync"
	"unique"
	"unicode"
	"unicode/utf8"
	"fmt"

	"github.com/emad-elsaid/xlog/markdown/ast"
	"github.com/pnppl/wikilink"
	"github.com/emad-elsaid/xlog/markdown/parser"
	"github.com/emad-elsaid/xlog/markdown/renderer"
	"github.com/emad-elsaid/xlog/markdown/text"
	"github.com/emad-elsaid/xlog/markdown/util"
)

var KindPageLink = ast.NewNodeKind("PageLink")

type PageLink struct {
	ast.BaseInline
	Page Page
}

func (*PageLink) Kind() ast.NodeKind {
	return KindPageLink
}

func (p *PageLink) Dump(source []byte, level int) {
	m := map[string]string{
		"value": p.Page.Name(),
	}
	ast.DumpHelper(p, source, level, m, nil)
}


func Backlinks(p Page) []Page {
	if IsIgnoredPath(p.Name()) {
			return nil
	}

	pages := MapPage(context.Background(), func(a Page) Page {
		if IsIgnoredPath(a.Name()) || a.Name() == p.Name() {
			return nil
		}
		_, tree := a.AST()
		if containLinkTo(tree, p) {
			return a
		}
		return nil
	})

	return PageTitleSort(pages)
}

func containLinkTo(n ast.Node, p Page) bool {
	if n.Kind() == KindPageLink {
		t, _ := n.(*PageLink)
		if t.Page.FileName() == p.FileName() {
			return true
		}
	}
	if n.Kind() == ast.KindLink {
		t, _ := n.(*ast.Link)
		dst := string(t.Destination)

		// link is absolute: remove /
		if strings.HasPrefix(dst, "/") {
			path := strings.TrimPrefix(dst, "/")
			if string(path) == p.Name() {
				return true
			}
		} else { // link is relative: get relative part
			// TODO: what if another folder has the same filename?
			// * just ignore that fact
			// * dont support relative paths
			// there is no way to know who is the parent folder
			base := path.Base(p.Name())
			if dst == base {
				return true
			}
		}
	}
	if wl, ok := n.(*wikilink.Node); ok {
		if ! wl.Embed {
			dst := string(wl.Target)
			if strings.HasPrefix(dst, "/") {
				path := strings.TrimPrefix(dst, "/")
				if string(path) == p.Name() {
					return true
				}
			} else {
				base := path.Base(p.Name())
				if dst == base {
					return true
				}
			}
		}
	}

	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if containLinkTo(c, p) {
			return true
		}

		if c == n.LastChild() {
			break
		}
	}

	return false
}


func RelatedPages(p Page) []Page {
	if IsIgnoredPath(p.Name()) {
		return nil
	}

	_, tree := p.AST()
	found_hashtags := FindAllInAST[*Hashtag](tree)
	hashtags := map[unique.Handle[string]]bool{}
	for _, v := range found_hashtags {
		hashtags[v.Unique] = true
	}

	// this stuff runs concurrently so we need this to prevent a crash from multiple simultaneous writes to pages_with_counts. there's probably a better way to do it
	var mu sync.Mutex
	pages_with_counts := map[Page]int{}
	pages := MapPage(context.Background(), func(rp Page) Page {
		if rp.Name() == p.Name() {
			return nil
		}

		_, tree := rp.AST()
		page_hashtags := FindAllInAST[*Hashtag](tree)
		page_shared_count := 0
		for _, h := range page_hashtags {
			if _, ok := hashtags[h.Unique]; ok {
				page_shared_count++
			}
		}
		if page_shared_count > 0 {
			mu.Lock()
			pages_with_counts[rp] = page_shared_count
			mu.Unlock()
			return rp
		}

		return nil
	})

	// sort by tags in common
	slices.SortFunc(pages, func(a, b Page) int {
		if pages_with_counts[a] == pages_with_counts[b] {
			return PageTitleCompare(a, b)
		}
		if pages_with_counts[a] > pages_with_counts[b] {
			return -1
		}
		return 1
	})

	// shrink
	limit := 5
	if len(pages) > limit {
		// subsort least relevant subset by modtime instead of alpha
		if pages_with_counts[pages[limit-1]] == pages_with_counts[pages[limit]]	{
			irrelevant_subset_start := limit - 1
			for i := limit - 1; i >= 0 ; i -- {
				if pages_with_counts[pages[i]] == pages_with_counts[pages[limit-1]] {
					irrelevant_subset_start = i
				}
			}
			slices.SortFunc(pages[irrelevant_subset_start:len(pages)-1], func(a, b Page) int {
				if modtime := b.ModTime().Compare(a.ModTime()); modtime != 0 {
					return modtime
				}
				// alpha still wins eventually
				return PageTitleCompare(a, b)
			})
		}
		pages = pages[:limit]
	}

	return pages
}


type Hashtag struct {
	ast.BaseInline
	Value  []byte
	Unique unique.Handle[string]
}

func (h *Hashtag) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindHashtag, renderHashtag)
}

func (h *Hashtag) Trigger() []byte {
	return []byte{'#'}
}

func (h *Hashtag) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	l, _ := block.PeekLine()
	if len(l) < 1 {
		return nil
	}

	var line string = string(l)

	var i int
	for ui, c := range line {
		if ui == 0 {
			i += utf8.RuneLen(c)
			continue
		}

		if !(unicode.In(c, unicode.Letter, unicode.Number, unicode.Dash) || c == '_') || unicode.IsSpace(c) {
			break
		}

		i += utf8.RuneLen(c)
	}
	if i > len(line) || i == 1 {
		return nil
	}

// no hashtags that are all digits
	for ui, c := range line[1:i] {
		if c < '0' || c > '9' {
			break
		}
		if ui == len(line[1:i]) - 1 {
			return nil
		}
	}

	block.Advance(i)
	tag := line[1:i]
	return &Hashtag{
		Value:  []byte(tag),
		Unique: unique.Make(strings.ToLower(tag)),
	}
}

func (h *Hashtag) Dump(source []byte, level int) {
	m := map[string]string{
		"Value": fmt.Sprintf("%#v", h.Value),
	}
	ast.DumpHelper(h, source, level, m, nil)
}

var KindHashtag = ast.NewNodeKind("Hashtag")

func (h *Hashtag) Kind() ast.NodeKind {
	return KindHashtag
}

type HashtagGemtext struct {
	*Hashtag
}

func (h *HashtagGemtext) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindHashtag, renderHashtagGemtext)
}

// HTML
func renderHashtag(writer util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	return renderHashtagGeneric(writer, source, n, entering, "html")
}

func renderHashtagGemtext(writer util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	return renderHashtagGeneric(writer, source, n, entering, "gemtext")
}

func renderHashtagGeneric(writer util.BufWriter, source []byte, n ast.Node, entering bool, format string) (ast.WalkStatus, error) {
	if !entering || n.Kind() != KindHashtag {
		return ast.WalkContinue, nil
	}

	tag := n.(*Hashtag)
	switch format {
		case "html":
			fmt.Fprintf(writer,
				`<a href="/+/tag/%s" class="tag%s" id="tag-%s" name="tag-%s" data-pagefind-meta="tag-%s:%s" data-pagefind-filter="hashtag:%s"%s>#%s</a>`,
				tag.Value, tagColor(string(tag.Value)), tag.Value, tag.Value, tag.Value, tag.Value, tag.Value, titleDesc(string(tag.Value)), tag.Value)
		case "gemtext":
			fmt.Fprintf(writer, `%s=> /+/tag/%s #%s`, "\n", tag.Value, tag.Value)
	}
	RegisterBuildPage(fmt.Sprintf("/+/tag/%s", tag.Value), true)
	RegisterBuildPage(fmt.Sprintf("/+/tag/%s", strings.ToLower(string(tag.Value))), true)
	return ast.WalkContinue, nil
}
