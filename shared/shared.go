// Package shared holds what the three clients have in common as data:
// the colour themes, the weather codes, the health scales and the sources
// one can choose from. The
// Android app carries copies of the JSON files (`just shared`), and a
// test there checks that they are the same.
package shared

import _ "embed"

//go:embed themes.json
var Themes []byte

//go:embed codes.json
var Codes []byte

//go:embed health.json
var Health []byte

//go:embed sources.json
var Sources []byte
