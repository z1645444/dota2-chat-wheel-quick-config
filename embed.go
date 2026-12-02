package main

import "embed"

//go:embed all:frontend/dist
var assets embed.FS

//go:embed chat-wheel-items.json
var chatWheelItemsJSON []byte

//go:embed recommended-layouts.json
var recommendedLayoutsJSON []byte
