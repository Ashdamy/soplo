package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// idiomasDeWindows da los idiomas en que esta persona ve Windows, en orden.
func idiomasDeWindows() []string {
	l, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return l
}

func archivoIdioma(r Rutas) string { return filepath.Join(r.Local, "Soplo", "idioma.txt") }

func idiomaGuardado(r Rutas) string {
	b, _ := os.ReadFile(archivoIdioma(r))
	return strings.TrimSpace(string(b))
}

func guardarIdioma(r Rutas, l string) {
	os.MkdirAll(filepath.Dir(archivoIdioma(r)), 0o700)
	os.WriteFile(archivoIdioma(r), []byte(l), 0o600)
}
