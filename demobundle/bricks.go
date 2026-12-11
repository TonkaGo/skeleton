package demobundle

import (
    "embed"
    "io/fs"

    "github.com/tonkago/tonkago/bundle"
)

// Demo bricks ship inside the bundle binary. The host loads them
// before the project bricks directory, so a project folder with the
// same key overrides the bundle brick.
//
//go:embed all:bricks
var demoBundleBricks embed.FS

// Bricks implements bundle.BrickProvider.
func (b *demoBundle) Bricks() bundle.BrickSource {
    sub, err := fs.Sub(demoBundleBricks, "bricks")
    if err != nil {
        return bundle.BrickSource{}
    }
    return bundle.BrickSource{FS: sub, Root: "."}
}
