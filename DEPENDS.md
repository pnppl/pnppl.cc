# Build dependencies
- Go: Go (and the libraries in `xlog/go.mod`) is AFAIK still the only thing that's required to build this version of xlog (well and some site paths that I wrote into it need to match lol)
- fish shell is needed to run all the scripts
- fdfind and sd, plus GNU find and sed
- recutils (check recfile integrity)
- curl (fetch guestbook)
- pagefind (for site search)
- pandoc (for epub)
- tree (for sitemap)
- zip (Info-ZIP)
- caesiumclt, efficient compression tool, and minify (golang-github-tdewolff-minify)

## apt
git golang fish recutils fd-find sed sd pandoc tree minify zip curl

## cargo
pagefind caesiumclt

## manual
https://github.com/fhanau/Efficient-Compression-Tool
