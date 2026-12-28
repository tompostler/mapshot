# Render config

`mapshot render` starts Factorio with a temporary copy of the user's `config.ini` in which `show-tree-distortion` is `false`.

## Why trees must not sway

A still image gains nothing from sway, but sway makes almost every wilderness tile differ from one render to the next.
Identical tiles are what lets an upload or a cache skip the parts of the map that did not change.

Two saves of the same map, 22.6 game hours apart, rendered with `--tilemin 32 --area all`:

| | Trees sway | Trees are still |
|---|---|---|
| Byte-identical tiles | 583 of 3,111 (19%) | 2,564 of 3,111 (82%) |

The second render also used a lower `minjpgquality`, but the pixel differences in the first were confined to the trees in the wilderness tiles inspected.
Tiles with moving entities, such as belts and machines, still change on every render, because `take_screenshot` has no option to freeze them.

## Why a config file

- `take_screenshot` can fix the daylight and the water, but has no parameter for trees.
- A mod cannot change graphics settings, so the in-game `/mapshot` command cannot do this and the README tells users which setting to change.
- Factorio has no command line option for this setting, only `--config` to choose the whole file.
- Editing the user's own `config.ini` would change their normal game, and an interrupted render would leave it changed.

## Limits

- The copy works from a temporary directory because the default config locates the data directories through `__PATH__system-write-data__` rather than relative to itself.
- If `<datadir>/config/config.ini` does not exist, the render continues with swaying trees and says so.
- If `--factorio_extra_args` contains `--config` or `-c`, that config is used untouched.
