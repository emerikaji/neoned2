package web

import (
	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

func Layout() Node {
	return HTML5(HTML5Props{
		Title:       "Neoned",
		Description: "Nantes transportation built for the modern Web.",
		Language:    "en",
		Head: []Node{
			Meta(Charset("utf-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
			Meta(Name("mobile-web-app-capable"), Content("yes")),
			Meta(Name("apple-mobile-web-app-status-bar-style"), Content("default")),
			Meta(Name("apple-mobile-web-app-title"), Content("Neoned")),
			Link(Rel("apple-touch-icon"), Href("/static/icon-smallmask.png")),
			Link(Rel("manifest"), Href("/static/manifest.webmanifest")),
			Script(
				Type("text/javascript"),
				Src("https://cdn.twind.style/@twind/cdn@1.0.8/cdn.global.min.js"),
				Integrity("sha384-C9l5fLiBbEys3CocYHUl4xemXauZ4Yb9tj9F70eU1egBQxiZrfPJFoI42S+qRQXQ"),
				CrossOrigin("anonymous"),
			),
			Script(
				Type("text/javascript"),
				Src("https://cdn.jsdelivr.net/npm/htmx.org@2.0.11/dist/htmx.min.js"),
				Integrity("sha384-2OatzQy1H+Zd/IIrjr1TcuDGqLXeHhbooAyJY1KdQMKnr4LZ22k31GBLdYKHmVjg"),
				CrossOrigin("anonymous"),
			),
			Script(
				Type("text/javascript"),
				Src("/static/twind.js"),
			),
			Script(
				Type("text/javascript"),
				Src("/static/loc.js"),
				Defer(),
			),
		},
		Body: page(),
	})
}
