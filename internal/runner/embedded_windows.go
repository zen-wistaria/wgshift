//go:build load_wgnt_from_rsrc

package runner

// The upstream driver switches to its resource loader with the same build tag.
func init() { embeddedDriver = true }
