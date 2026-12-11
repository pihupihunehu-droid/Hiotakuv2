package main

import "hiotakuv2/internal/runserver"

// Root main exists so Render's default Go build (`go build -o app` in the
// repo root) also works. The canonical entry point is cmd/server/main.go;
// both delegate to runserver.Run.
func main() {
	runserver.Run()
}
