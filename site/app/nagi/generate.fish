argparse 'i/in=' 'o/out=' -- $argv
set in "$_flag_in"
set out "$_flag_out"

set alphabet (string split '' '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz')
function base62
	set num "$argv[1]"
	set result ''
	if test $num -eq 0
		echo -n 0
	end
	while test $num -gt 0
		set remainder (math $num % 62)
		set index (math $remainder + 1)
		set result "$alphabet[$index]$result"
		set num (calc $num // 62)
	#		echo "remainder = $remainder; index = $index; result = $result; num = $num"
	end
	echo -n "$result"
end

function print_html
	set PREV (base62 $argv[1]) # INT
	set CURR $argv[2] # STRING
	set NEXT (base62 $argv[3]) # INT
	set INDEX (base62 $argv[4]) # INT
	set CURR_ROOT (string split --no-empty -f 2 '/' "$CURR")
#	echo -n "<!--#include file=\"!0.htm\"-->$PREV.htm<!--#include file=\"!1.htm\"-->$CURR\">open</a> | <a href=\"$NEXT.htm\">next</a></h1><iframe src=\"$CURR<!--#include file=\"!2.htm\"-->$CURR\">$CURR<!--#include file=\"!3.htm\"-->" > "$out/$INDEX.htm"
	# generate framesets
	echo -n "<!--#include file=\"!t.htm\"-->$CURR_ROOT<!--#include file=\"!0.htm\"-->$INDEX<!--#include file=\"!1.htm\"-->$CURR<!--#include file=\"!2.htm\"-->$CURR\">$CURR<!--#include file=\"!3.htm\"-->" > "$out/$INDEX.htm"
	# generate navs
	echo -n "<!--#include file=\"!4.htm\"-->$PREV<!--#include file=\"!5.htm\"-->$CURR<!--#include file=\"!6.htm\"-->$NEXT<!--#include file=\"!7.htm\"-->" > "$out/_$INDEX.htm"
end

# randomize
sort -R "$in" > ".smallweb-shuffled.txt"
set in ".smallweb-shuffled.txt"

## There's an off-by-one in here somewhere

# handle first element
set last (math (count (cat $in)) - 1)
print_html $last (head -1 $in) 1 0
echo -n "1/$(math $last + 1)"

# handle middle elements
set i 1
for line in (tail -n +2 $in)
	print_html (math $i - 1) "$line" (math $i + 1) $i
	echo -n " $(math $i + 1)/$(math $last + 1)"
	set i (math $i + 1)
end

# handle last element
print_html (math $last - 1) (tail -1 $in) 0 $last
echo -n " $(math $last + 1)/$(math $last + 1)"

for ssi in !*.htm
	cp "$ssi" "$out/$ssi"
end
cp "_index.html" "$out/index.html"
