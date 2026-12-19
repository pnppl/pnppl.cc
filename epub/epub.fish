set scratch_dir './.epub_tmp'
set out 'site/txt/!pnppl.epub'
set out_txt 'site/txt/!pnppl-min.epub'
set markdown_features markdown-smart+ascii_identifiers+space_in_atx_header+backtick_code_blocks+fenced_code_attributes+pipe_tables+strikeout+footnotes+lists_without_preceding_blankline+hard_line_breaks+autolink_bare_uris+wikilinks_title_before_pipe

function fixup
    set file $argv
	set title (string trim (head -1 $file))
	set date (string sub -e 10 (path basename $file))
	if test (path basename -E "$file") = "about" -o (path basename -E "$file") = "pnppl"
		set date (date -d @(path mtime "$file") -Idate)
	end
	set filename $scratch_dir/$(path basename $file)
	# has no title, create one
	if test (string sub -l 2 $title) != "# "
		set title (string shorten -m 70 $title)
		echo "# $title" >> $filename &&
		echo -e "<span class=\"date\">$date</span>\n" >> $filename &&
		cat $file >> $filename
	# has title, don't duplicate it
	else
		echo "$title" >> $filename &&
		echo -e "<span class=\"date\">$date</span>\n" >> $filename &&
		tail -n +2 $file >> $filename
	end
	# my shruggie!! (this is just \ -> \\)
	sed -i 's/\\\\/\\\\\\\\/g' $filename
	# fix footnotes without fucking everything up with pandoc's inscrutable --file-scope
	sed -i -E "s/\[\^/\[\^$(path basename -E $file)-/g" $filename
	# remove A/V embeds
	sed -i -E 's/!\[\[.+(mp4|mkv|webm|mp3|wav|flac|ogg|ogv|oga|m4a)\]\]//g' $filename
end


# text-only version
set img_wiki (grep -iE --files-with-match '\[\[[^]]+\.(gif|png|jpe?g)\]\]' site/txt/20*.md) &&
set img_html (grep -iE --files-with-match 'src=".+\.(gif|png|jpe?g)"' site/txt/20*.md) &&

rm -rf $scratch_dir
mkdir $scratch_dir &&
cat site/txt/about.md | sd -f ms '## Install Victor Mono.+/center>' '' > $scratch_dir/about.md &&
for file in site/txt/{pnppl,20*}.md
    if contains $file $img_wiki $img_html
        continue
    end
    fixup $file
end &&
pandoc -o $out_txt -f $markdown_features --toc --reference-location=section --metadata title="pnppl.cc (text only)" --epub-metadata="epub/epub.xml" --epub-title-page=true --css="epub/epub.css" --resource-path=site/txt $scratch_dir/*.md &&

# full version
rm -rf $scratch_dir &&
mkdir $scratch_dir &&
cat site/txt/about.md | sd -f ms '## Install Victor Mono.+/center>' '' > $scratch_dir/about.md &&
for file in site/txt/{about,pnppl,20*}.md
    fixup $file
end &&
pandoc -o $out -f $markdown_features --toc --reference-location=section --metadata title="pnppl.cc" --epub-metadata="epub/epub.xml" --epub-title-page=true --css="epub/epub.css" --resource-path=site/txt $scratch_dir/*.md &&

if test $status -ne 0
	echo "!!----- EPUB FUCKED UP -----!!"
	set return 1
else
	echo "! epub success !"
	set return 0
end
rm -rf $scratch_dir
return $return
