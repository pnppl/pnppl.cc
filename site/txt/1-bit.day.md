# 1-bit.day
#pixel-art #code #fav

!1bitday ../img/1bitday ../img/1bitday/insecure.club/cat ../img/1bitday/insecure.club/prot ../img/1bitday/emoji

You can grab these all at once here: [[../img/1bitday/!1bitday.zip]]

~~I make them on [[1-bit.day|https://1-bit.day/pnppl]].~~ 1-bit.day got abandoned shortly after I took up using it; it's now been totally killed off. I still make B&W 16x16 pixel art and add it here. (Note that a few are really 2-bit: black + white + transparent.) **Also see the [[Hot Pixels Gallery|http://gb.pnppl.cc/gallery/]] for art in this format submitted by visitors.**

I've started experimenting with color versions. I suppose these would be 3-bit.day since they use up to eight colors.

!1bitday ../img/1bitday/color

---

If you have ImageMagick installed, you can find the non-1-bit ones like this: `identify **.gif | grep -v 2c` (you might need to `shopt -s globstar` first, if you're using bash).

Get rid of all the cheats at once: `rm $(identify **.gif | grep -v 2c | awk '{print $1}')`

---

Here's the Python script I wrote to convert the files spit out by 1-bit.day:
```python
#!/usr/bin/env python3
# turns 1024x1024 pixel art from 1-bit.day into actual size
# if filename contains 8x8 or 32x32 it will switch from default 16x16; override this by passing arg
# args: filename format=gif size=16/auto
# dumps to stdout

from sys import argv, stdout
from PIL import Image, ImageOps

output = "gif"
size = 16
if len(argv) < 2:
	print("args: filename format=gif size=16/auto")
	exit(1)
image = Image.open(argv[1])
if "32x32" in argv[1]:
	size = 32
elif "8x8" in argv[1]:
	size = 8
if len(argv) > 2:
	output = argv[2]
if len(argv) > 3:
	size = int(argv[3])
image.resize((size, size), Image.Resampling.NEAREST, (256, 256, 768, 768)).save(stdout.buffer, format=output)
```

I used it like this:
```sh
1bitday.py pixel-art-16x16-1_1.png > out.gif
```

<style><!--
a.onebitday {
	text-decoration: none;
	display: inline-block;
	line-height: 0;
}
img.onebitday {
	width: 72px;
	height: 72px;
	image-rendering: crisp-edges;
	image-rendering: pixelated;
	border: 4px solid black;
}
.onebitday + p {
	margin-top: 1em
}
img.onebitday[src*="insecure.club"],
img.onebitday[src*="/color"],
img.onebitday[src*="/emoji"] {
	border-color: transparent;
}
img.onebitday[src*="butterfly"] {
	background: white;
}
@media (prefers-color-scheme: dark) {
	img.onebitday[src*="insecure.club"] {
		filter: invert();
	}
	img.onebitday[src*="gopher"] {
		filter: none;
	}
}
--></style>
