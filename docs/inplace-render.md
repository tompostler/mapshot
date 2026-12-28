# In-place renders

`mapshot render --inplace` updates `<savename>/d-latest/` instead of creating a new `d-<hash>/` directory.
It exists for people who publish the same map again and again: only changed tiles need uploading, only one copy is stored, and tiles can be cached for as long as you like.

## Flow

1. The CLI passes the directory names to the mod through `overrides.lua`, because only the CLI can do step 3.
2. The mod renders into `d-staging/`, which it clears first in case an earlier render was interrupted, and points `index.html` at `d-latest/`.
3. Once Factorio has exited, the CLI compares each tile with the one in `d-latest/` and moves over only those that differ.
4. The CLI writes `tiles.json`, moves `mapshot.json` over, then removes tiles that are no longer in the render and `d-staging/`.
5. The viewer sees `tile_hashes` in `mapshot.json`, loads `tiles.json` and adds `?v=<hash>` to the URL of each tile.
   If `tiles.json` cannot be loaded, it uses the plain URLs, so the map still shows but tiles can be as old as the cache allows.

The in-game `/mapshot` command cannot render in place, because the modding API can neither read the images back nor compare them.

## Why it is shaped this way

- **Modification times survive for unchanged tiles.**
  Factorio rewrites every file, so without the merge every tile looks new to tools such as `azcopy sync`.
- **The hash is in the query string, not in the filename.**
  Hashed filenames would leave the old version of every changed tile behind, needing garbage collection.
- **The hash is of the content, not a render ID or a modification time.**
  Anything else changes the URL of tiles that did not change, which defeats the cache.
- **The names are fixed rather than derived from the save.**
  A `d-<hash>` name depends on the tick and the map but not on the render settings, so rendering a save again with other settings reuses the name with different tiles.
- **A render without any tile is an error**, so that a failed render cannot wipe the published one.

It only pays off because the CLI also stops trees from swaying; see [render-config.md](render-config.md) for the numbers.

## Publishing order

Upload the tiles before `tiles.json`.
In the other order, a visitor can request the new `?v=` of a tile while the server still has the old image, and a cache then keeps that wrong image under the new URL.

The reverse is mostly harmless: a visitor with the old `tiles.json` can cache a new image under the old hash, which only matters if the tile later returns to exactly its old content.
