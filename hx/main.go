package hx

import (
	"log"

	"github.com/senforsce/tndr0cean/router"
)

type ValidRoute string

var Routes map[ValidRoute]string

func Initialise() {
	log.Println("Senforsce HTMX initialized")
}

func Route(app *router.Tndr0cean, path string, handler router.Handler) {
	app.Get(path, handler)
}

type GET struct {
	Path string
}

type POST struct {
	Path string
}
