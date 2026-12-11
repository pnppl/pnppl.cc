function htmlify
#	set temp "$LC_ALL" &&
#	export LC_ALL=C &&
	echo -n '' > $argv.html &&
	for line in (cat $argv.md)
		if test (string sub -l 2 "$line") = '# '
			echo "<h1>$line</h1>" >> $argv.html
		else if test (string sub -l 3 "$line") = '## '
			echo "<h2>$line</h2>" >> $argv.html
		else if test (string sub -l 3 "$line") = '###'
			echo "<h3>$line</h3>" >> $argv.html
		else if string length -q "$line"
			echo "<a href=\"$line\">$line</a><br>" >> $argv.html
		else
			echo '' >> $argv.html
		end
	end
#	export "LC_ALL=$temp"
end

echo HTTPS...
cat links.md | grep '^h' > .links-sec.txt &&
sed -i 's|http://|https://|g' .links-sec.txt &&
fish ../nagi/generate.fish --in=".links-sec.txt" --out=".p"

echo
echo
echo HTTP...
cat links.md | grep '^http:' > .links-http.txt &&
cat links-http-only.md | grep '^h' >> .links-http.txt &&
fish ../nagi/generate.fish --in=".links-http.txt" --out=".p-http"

set NUM_SITES (cat .links-sec.txt | count)
set NUM_HTTP_SITES (cat .links-http.txt | count)
cat index.html.templ |
sed "s/NUM_SITES/$NUM_SITES/g" |
sed "s/NUM_HTTP_SITES/$NUM_HTTP_SITES/g" > index.html

cat links.md links-http-only.md > links-combined.md
htmlify links-combined

htmlify blocked
