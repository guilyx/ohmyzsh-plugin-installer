package catalog

import "embed"

//go:embed plugins.yaml bundles.yaml
var FS embed.FS
