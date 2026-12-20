# fish: sideload to Playdate
#fish #code #advent-of-kluge

[[Advent of Kludge|https://aoeu.us/advent-of-kludge/index.html]] day n + 0 / whatever

```fish
function playdate
	switch "$argv[1]"
		case "init"
			stty -F /dev/ttyACM0 115200 raw -echo &&
			echo "datadisk" > /dev/ttyACM0 ||
			echo "make sure the Playdate is unlocked"
		case "mount"
			sudo mount -o uid=$USER /dev/disk/by-label/PLAYDATE /media/$USER/PLAYDATE
		case "umount"
			sync
			sudo umount /media/$USER/PLAYDATE
			sudo eject /dev/disk/by-label/PLAYDATE
		case "cp"
			for file in $argv[2..]
				rsync -r --fsync (path basename "$file") /media/$USER/PLAYDATE/Games/
			end
		case "up"
			playdate init &&
			sleep 4s &&
			playdate mount &&
			sleep 1s &&
			playdate cp $argv[2..] &&
			playdate umount
		case '*'
			echo init mount cp umount up
	end
end
```

Extract games to folders ending in .pdx, then `playdate up *.pdx`.

I was gonna script the extracting too, but the way release zips are named and structured is not always consistent so whatever. `for file in *.zip; unar -forks skip $file; end`
