package graphview

import (
	_ "embed"
)

//go:embed assets/vis-network.min.js
var VisNetworkAsset []byte

// VisNetworkVersion is the pinned version of the vendored vis-network library.
const VisNetworkVersion = "10.1.2"
