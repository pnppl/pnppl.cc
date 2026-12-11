argparse 'c/commit=?' 'm/mobile=?' 'n/nomod=?' -- $argv &&
set msg "deploy.fish $(date --rfc-3339='seconds')" &&
if set -q _flag_commit
	set msg $_flag_commit
end
if set -q _flag_mobile
	pkill crond &&
	rsync -avh --progress --update "$_flag_mobile" site/txt/
end

rm -rf site/.pagefind/ &&
rm -rf site/sitemap/index.html &&
#	site/txt/!txt.zip \
#	site/img/1bitday/!1bitday.zip \
#	site/img/comics/!comics.zip \
#	site/img/photos/!photos.zip &&
curl https://pnppl.cc/.gb.txt > site/.gb.txt &&
curl https://gb.pnppl.cc/gb.tsv > gb.tsv.bak &&
fish build.fish &&
git stash -u &&
git pull &&
fish set_mtimes.fish &&
git stash pop -q &&
if not set -q _flag_nomod
	fish save_mtimes.fish
end
git add *.* \
	epub/ \
	map/ \
	xlog/ \
	site/txt/ \
	site/img/ \
	site/app/ \
	site/vid/ \
	site/audio/ \
	site/prairieland/ \
	site/shrine/ \
	site/*.txt \
	site/.gb.txt \
	site/favicon.ico &&
git commit -m "$msg" &&
git push &&

pagefind --site "site/" --output-subdir ".pagefind/" --root-selector "#main" --exclude-selectors "aside, time, .button, .buttons, .menu, .excerpt, #backlinks, #badge, #email, #footnotes, #see-also" --include-characters "#" --glob "*/*.{html}" --force-language "en" &&
zip -rq -FS site/txt/!pnppl-txt.zip site/txt/ -i \*.md &&
zip -rq -FS site/img/1bitday/!1bitday.zip site/img/1bitday/ -i \*.gif &&
#set imagetypes '*.gif' '*.jpg' '*.jpeg' '*.png'
#zip -rq -FS -0 site/img/comics/!comics.zip site/img/comics/ -i $imagetypes  &&
#zip -rq -FS -0 site/img/photos/!photos.zip site/img/photos/ -i $imagetypes &&
sed -i "s/EPUB_SIZE/$(ls -hl ~/pnppl.cc/site/txt/!pnppl.epub | cut -d ' ' -f5)/" site/index.html &&
sed -i "s/HTML_SIZE/$(ls -hl ~/pnppl.cc/site/txt/!pnppl-html.zip | cut -d ' ' -f5)/" site/index.html &&
sed -i "s/TXT_SIZE/$(ls -hl ~/pnppl.cc/site/txt/!pnppl-txt.zip | cut -d ' ' -f5)/" site/index.html &&
fish html.fish &&
for zip in site/**/*.zip
	zip -q $zip readme.txt
end &&
fish epub/epub.fish &&
# optimize
caesiumclt -R --lossless --same-folder-as-input site/+/thumb/ &&
ect -9 --strict -recurse site/+/thumb/ &&
for file in site/**/*.{zip,epub}
	ect -9 --strict -zip $file
end &&
fish map/sitemap.fish &&
fish redirect.fish &&
zip -qr site/txt/!pnppl-html.zip site/sitemap/ &&
chmod -R 755 site/ &&
for file in (fdfind -I -t f . site/); chmod 644 $file; end &&
lftp -e "set ftp:skey-force; mirror --reverse --parallel=20  --dereference --delete site/ /; chmod 666 .gb.txt; put site/app/wcb/wcb.html -o app/wander/wcb.html; exit" -u pnppl,$FTP_PASSWORD w10.host

if test $status -ne 0
	echo " !! ~~~~~~~ DEPLOY FAILED! ~~~~~~ !! "
	set return 1
else
	echo "! DEPLOY OK !"
	set return 0
end

if set -q _flag_mobile
	crond &
end

return $return
