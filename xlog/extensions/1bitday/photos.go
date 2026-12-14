package photos

import (
	"embed"
	"html/template"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/emad-elsaid/xlog/markdown/ast"

	"github.com/emad-elsaid/types"
	"github.com/emad-elsaid/xlog"
	"github.com/emad-elsaid/xlog/extensions/shortcode"
	_ "golang.org/x/image/webp"
)

//go:embed templates
var templates embed.FS

var supportedExt = types.Slice[string]{".jpg", ".jpeg", ".gif", ".png"}

func init() {
	xlog.RegisterExtension(Photos{})
}

type Photos struct{}

func (Photos) Name() string { return "photos" }
func (Photos) Init() {
	shortcode.RegisterShortCode("1bitday", shortcode.ShortCode{Render: photosShortcode("1bitday")})
	shortcode.RegisterShortCode("p180x250", shortcode.ShortCode{Render: photosShortcode("p180x250")})
	xlog.RegisterTemplate(templates, "templates")
}

type Photo struct {
	Original  string
}

func (p *Photo) Name() string {
	base := path.Base(p.Original)
	ext := path.Ext(base)
//	println(p.Original)
	_, chunk, _ := strings.Cut(p.Original, "1bitday")
//	println(chunk)
	folder := strings.Split(chunk, "/")
//	println(folder[1])
	attr := ""
	if len(folder) > 2 && base[:len(base)] != folder[1] {
		attr = " (" + folder[1] + ")"
	}
	return base[:len(base)-len(ext)] + attr
}

func (p *Photo) FileName() string         { return p.Original }
func (*Photo) Exists() bool             { return false }
func (*Photo) Content() xlog.Markdown   { return "" }
func (*Photo) Delete() bool             { return false }
func (*Photo) Write(xlog.Markdown) bool { return false }
func (*Photo) ModTime() time.Time       { return time.Time{} }
func (*Photo) AST() ([]byte, ast.Node)  { return nil, nil }
func (p *Photo) Render() template.HTML {
	return xlog.Partial("photo", xlog.Locals{"photo": p})
}

func NewPhoto(path string) (*Photo, error) {
//	stat, err := os.Stat(path)
//	if err != nil {
//		return nil, err
//	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return &Photo{
		Original:  path,
	}, nil
}

func photosShortcode(tpl string) func(xlog.Markdown) template.HTML {
	return func(input xlog.Markdown) template.HTML {
		dirs := strings.Split(strings.TrimSpace(string(input)), " ")
		var err error
		photos := []*Photo{}
		for _, p := range(dirs) {
			pics, err := filepath.Glob(p + "/*.gif")
			if err != nil {
				return template.HTML(err.Error())
			}
			for _, file := range pics {
				photo, err := NewPhoto(file)
				if err != nil {
					return template.HTML(err.Error())
				}

				photos = append(photos, photo)
			}
		}

		if err != nil {
			return template.HTML(err.Error())
		}

		slices.SortFunc(photos, func(i, j *Photo) int {
			diri := path.Dir(i.FileName())
			dirj := path.Dir(j.FileName())
			if diri != dirj {
				return strings.Compare(diri, dirj)
			}
			return strings.Compare(i.Name(), j.Name())
		})

		return xlog.Partial(tpl, xlog.Locals{
			"photos": photos,
		})
	}
}

func resizeHandler(r xlog.Request) xlog.Output {
	return func(w xlog.Response, r xlog.Request) { }
}

func photoHandler(r xlog.Request) xlog.Output {
	return func(w xlog.Response, r xlog.Request) { }
}
