//go:build linux || darwin || freebsd

package icon

import (
	_ "embed"
)

//go:embed lrp.png
var Data []byte