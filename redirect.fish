set in site/txt/aliases.rec

function write
	set src "$argv[1]"
	set dest "$argv[2]"
	# we don't want to generate a redirect if we already have a page there
	if ! test -e "site/$src/index.html"
		mkdir -p "site/$src"
		echo \
"<!DOCTYPE html>
<html>
<head>
	<meta http-equiv=\"Refresh\" content=\"0; url='/$dest'\">
	<title>Redirecting to /$dest... | pnppl.cc</title>
</head>
<body>
	<p><a href=\"/$dest\">Redirecting to /$dest...</a></p>
</body>
</html>" > "site/$src/index.shtml"
		# .shtml so we can tell it apart from the others (already using .htm for something else)
	end
end

# get list of pages to redirect
for page in (recsel -t Alias -e 'alias != ""' -P page $in | string join0 | string split0 -n)
	# capitalizing it so the builtin doesn't cause problems
	for Alias in (recsel -t Alias -e "page = '$page'" -P 'alias' $in)
		# space to hyphen
		set Alias (string replace -a ' ' '-' "$Alias")
		write "$Alias" "$page"
	end
end

# let's also make redirects out of the non-date parts of filenames that start with dates i guess
for page in site/txt/2*.md
	set target (path basename -E "$page" | string lower)
	set friendly (string split -m 1 -f 2 -n '_' "$target")
	write "$friendly" "$target"
end
