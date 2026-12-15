# Downloads
#meta

## Prebaked
You can download the commonplace to read offline (or do whatever else you want with it).

The [[zipped HTML|/txt/!pnppl-html.zip]] will work locally approximately the same as the website, but it's geared toward reading the text; big assets like images are excluded. If you want those too, you can download and extract them into the same folder:
- [[just the images|https://git.gay/pnppl/pnppl.cc/archive/main:site/img.zip]]
- [[everything|https://git.gay/pnppl/pnppl.cc/archive/main:site.zip]]

The [[text files|/txt/!pnppl-txt.zip]] are readable in any editor as plain text (UTF-8), and should also be rendered reasonably well by most viewers with support for Markdown. For links to show properly, your viewer needs to support wikilinks in the form of `[[link text|http://url.com]]`. Like the HTML zip, assets are not included.

The [[epub|/txt/!pnppl.epub]] contains most entries as well as their images. Please let me know what you think if you read it!

## Meal Kit
You can get the full source (code and data) with git:
- [[git.gay|https://git.gay/pnppl/pnppl.cc]]: `git clone https://git.gay/pnppl/pnppl.cc.git`
- [[Codeberg|https://codeberg.org/pnppl/pnppl.cc]]: `git clone https://codeberg.org/pnppl/pnppl.cc.git`
- [[Github|https://github.com/pnppl/pnppl.cc]] `git clone https://github.com/pnppl/pnppl.cc.git`

It isn't written with other people in mind, but if you want to try to build the whole site from source yourself, navigate to the top level and run `fish build.fish`. (Or comment out the `git` and `lftp` parts in `deploy.fish` and run that for full fidelity.) An incomplete list of dependencies:
- Go
- fish shell
- recutils
- fdfind, sd
- GNU find, sed
- pagefind
- pandoc (for epub)
- tree (for sitemap)
- caesiumclt
- efficient compression tool
- minify (golang-github-tdewolff-minify)
- zip (Info-ZIP)

## Prairieland Zine Library
This project is managed somewhat separately from the rest of pnppl.cc and is not included in the above (every download would be huge!).
- [[HTML|//handthing.w10.site/prairieland-zines_html.zip]]
- [[screen PDF|//handthing.w10.site/prairieland-zines_screen-pdf.zip]]
- [[print PDF|//handthing.w10.site/prairieland-zines_print-pdf.zip]]
- [[text (md)|//handthing.w10.site/prairieland-zines_text-md.zip]]
- [[source|https://git.gay/pnppl/prairieland/archive/main.zip]] or clone from:
	- [[git.gay|https://git.gay/pnppl/prairieland]]: `git clone https://git.gay/pnppl/prairieland.git`
	- [[Codeberg|https://codeberg.org/pnppl/prairieland]]: `git clone https://codeberg.org/pnppl/prairieland.git`
	- [[Github|https://github.com/pnppl/prairieland]]: `git clone https://github.com/pnppl/prairieland.git`

## Hot Pixels Guestbook
Pics: `wget -mnp -A .gif http://gb.pnppl.cc/gif/`

Source:
- [[git.gay|https://git.gay/pnppl/gb]]: `git clone https://git.gay/pnppl/gb.git`
- [[Codeberg|https://codeberg.org/pnppl/gb]]: `git clone https://codeberg.org/pnppl/gb.git`
- [[Github|https://github.com/pnppl/gb]]: `git clone https://github.com/pnppl/gb.git`

## Misc.
- [[1-bit 16x16 art collection|1-bit.day]] ([[zip|../img/1bitday/!1bitday.zip]])
- Émile Reynaud's Praxinoscope Tarot ([[zip|../img/tarot/emile-reynaud-praxinoscope/!erp-tarot.zip]])
