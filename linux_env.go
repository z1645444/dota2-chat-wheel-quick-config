//go:build linux

package main

import "os"

// WebKitGTK's DMA-BUF renderer shows a blank window on NVIDIA drivers under
// Wayland; fall back to the safe renderer unless the user chose otherwise.
func init() {
	if os.Getenv("WEBKIT_DISABLE_DMABUF_RENDERER") != "" || os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	if _, err := os.Stat("/proc/driver/nvidia/version"); err == nil {
		_ = os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
	}
}
