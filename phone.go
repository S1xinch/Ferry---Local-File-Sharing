package main

import (
	_ "embed"
	"net/http"
)

// The icon and web app manifest let a phone keep a share on its home
// screen with Ferry's icon. They are public: the home screen asks for them
// without the login cookie, and they say nothing about what is shared.

//go:embed packaging/icons/touch.png
var touchIcon []byte

const webManifest = `{"name":"Ferry","short_name":"Ferry","start_url":"/","display":"standalone",` +
	`"background_color":"#f6f6f4","theme_color":"#f6f6f4",` +
	`"icons":[{"src":"/__ferry/icon.png","sizes":"512x512","type":"image/png"}]}`

func serveTouchIcon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(touchIcon)
}

func serveManifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+json")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write([]byte(webManifest))
}
