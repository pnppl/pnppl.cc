module github.com/emad-elsaid/xlog

go 1.24.0

toolchain go1.24.4

require (
	github.com/alecthomas/chroma/v2 v2.13.0
)

require (
	github.com/rwcarlsen/goexif v0.0.0-20190401172101-9e8deecbddbd
	golang.org/x/image v0.18.0
)

require (
	github.com/gorilla/csrf v1.7.3
	github.com/gorilla/securecookie v1.1.2 // indirect
	github.com/emad-elsaid/memoize v0.0.0-20241119212339-a0b57858a452
	github.com/emad-elsaid/types v0.0.4
	github.com/gorilla/websocket v1.5.1
	github.com/hashicorp/golang-lru/v2 v2.0.7
	github.com/rjeczalik/notify v0.9.3
	gitlab.com/greyxor/slogor v1.5.2
	golang.org/x/sync v0.6.0
	gopkg.in/yaml.v2 v2.3.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/stretchr/testify v1.11.1
	pgregory.net/rapid v1.2.0
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/dlclark/regexp2 v1.11.0 // indirect
	github.com/yuin/goldmark v1.4.13 // indirect
	golang.org/x/net v0.38.0 // indirect
	golang.org/x/sys v0.31.0 // indirect
)

require (
	git.sr.ht/~kota/goldmark-wiki v0.1.0
	git.sr.ht/~kota/fuckery v0.2.0
	github.com/forPelevin/gomoji v1.4.1
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/pnppl/wikilink v0.6.0
	git.sr.ht/~timetoplatypus/recfile v0.0.0-20260526000827-7529083f0aa0
)

replace github.com/pnppl/wikilink => ./markdown/wikilink
replace git.sr.ht/~timetoplatypus/recfile => ../recfile/
