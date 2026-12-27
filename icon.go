package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed assets/CIA-QR-Server-512.png
var iconPNG []byte

var appIcon = fyne.NewStaticResource(
	"CIA-QR-Server-512.png",
	iconPNG,
)
