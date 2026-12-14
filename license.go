// Package siaascli supplies the original CLI license to standalone builds.
package siaascli

import _ "embed"

// License is the same text distributed with the source and release assets.
//
//go:embed LICENSE
var License string
