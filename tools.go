//go:build tools

// This file pins dependencies that are imported by internal packages but not yet
// referenced in the main module, preventing go mod tidy from removing them.
package main

import (
	_ "github.com/BurntSushi/toml"
	_ "github.com/pilebones/go-udev/netlink"
	_ "github.com/sstallion/go-hid"
)
