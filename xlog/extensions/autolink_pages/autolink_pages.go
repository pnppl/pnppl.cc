package autolink_pages

import (
	"context"
	"embed"
	"html/template"
//	"path"
	"sort"
	"strings"
	"sync"
//	"fmt"
	_ "embed"
	"log/slog"
//	"os/exec"

	. "github.com/emad-elsaid/xlog"
//	"github.com/emad-elsaid/xlog/markdown/ast"
	east "github.com/emad-elsaid/xlog/markdown/extension/ast"
//	"github.com/pnppl/wikilink"
	"git.sr.ht/~timetoplatypus/recfile"
)

//go:embed templates
var templates embed.FS

type NormalizedPage struct {
	page           Page
	normalizedName string
	aliases        []string
	nodefault      bool
//	backlinks      []Page
}

type fileInfoByNameLength []*NormalizedPage

func (a fileInfoByNameLength) Len() int      { return len(a) }
func (a fileInfoByNameLength) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a fileInfoByNameLength) Less(i, j int) bool {
	return len(a[i].normalizedName) > len(a[j].normalizedName)
}

var autolinkPages []*NormalizedPage
var autolinkPage_lck sync.Mutex
var rec recfile.Database

func UpdatePagesList(Page) (err error) {
	autolinkPage_lck.Lock()
	defer autolinkPage_lck.Unlock()

	if len(rec.RecordSets) == 0 {
		rec = LoadRecfile("aliases")
	}

	ps := MapPage(context.Background(), func(p Page) *NormalizedPage {
		if IsIgnoredPath(p.Name()) {
			return nil
		}

		// get title
		content := p.Content()
		lines := strings.SplitN(string(content), "\n", 2)
		firstLine, err := NormalizeName(lines[0])
		if err != nil {
			slog.Error(err.Error() + " - falling back to firstline (mentions)")
			firstLine = lines[0]
		}

		// get aliases
		var aliases []string
		aliases, _ = GetFromRec("0", "page", p.Name(), "alias", rec)

		// check if we disabling title mentions
		nodefault := false
		def, err := GetFromRec("0", "page", p.Name(), "nodefault", rec)
		if err == nil && def[0] == "1" {
			nodefault = true
		}

		return &NormalizedPage{
			page:           p,
//			normalizedFileName: path.Base(strings.ToLower(p.Name())),
//			we might want to write a regex to strip out more than just h1
			normalizedName: strings.ToLower(firstLine),
			aliases:        aliases,
			nodefault:      nodefault,
//			backlinks:      nil,
		}
	})

	sort.Sort(fileInfoByNameLength(ps))
	/*
	pages := MapPage(context.Background(), func(a Page) *NormalizedPage {
		_, tree := a.AST()
		var backlinks []Page
		var curr *NormalizedPage
		for _, v := range ps {
			normal, _ := NormalizeName(a.Name())
			normal = strings.ToLower(normal)
			if normal == v.normalizedName || !containLinkTo(tree, v.page) || IsIgnoredPath(a.Name()) {
				continue
			}
			backlinks = append(backlinks, a)
			curr = v
		}

		return &NormalizedPage{
			page:           curr.page,
			normalizedName: curr.normalizedName,
			aliases:        curr.aliases,
			nodefault:      curr.nodefault,
			backlinks:      backlinks,
		}
	})

	autolinkPages = pages
	*/
	autolinkPages = ps
	return
}

func countTodos(p Page) (total int, done int) {
	_, tree := p.AST()
	tasks := FindAllInAST[*east.TaskCheckBox](tree)
	for _, v := range tasks {
		total++
		if v.IsChecked {
			done++
		}
	}

	return
}
/*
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
//			_ = p.HasBacklinks("yes")
			return a
		}
		return nil
	})

	return PageTitleSort(pages)
}
*/

func backlinksSection(p Page) template.HTML {
//	props := Properties(p)
//	return Partial("backlinks", Locals{"pages": props["backlinks"].Value()})
	return Partial("backlinks", Locals{"pages": p.Backlinks()})
}
/*
func containLinkTo(n ast.Node, p Page) bool {
	if n.Kind() == KindPageLink {
		t, _ := n.(*PageLink)
		if t.page.FileName() == p.FileName() {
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
*/
