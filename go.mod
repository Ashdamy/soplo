module soplo

go 1.26.0

require (
	github.com/jchv/go-webview2 v0.0.0
	golang.org/x/sys v0.0.0
)

require github.com/jchv/go-winloader v0.0.0 // indirect

// Copias incluidas en el repositorio: se compila sin descargar nada.
replace (
	github.com/jchv/go-webview2 => ./terceros/go-webview2
	github.com/jchv/go-winloader => ./terceros/go-winloader
	golang.org/x/sys => ./terceros/sys
)
