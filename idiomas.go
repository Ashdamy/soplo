package main

import (
	"embed"
	"encoding/json"
	"path"
	"strings"
)

// Cada archivo de ui/idiomas es un idioma. Para añadir uno basta con copiar
// es.json, traducirlo y guardarlo con su código: fr.json, pt.json...
//
//go:embed ui/idiomas/*.json
var archivosIdioma embed.FS

const idiomaGeneral = "en" // para quien usa Windows en un idioma que Soplo no tiene

func cargarTextos() (map[string]map[string]string, error) {
	textos := map[string]map[string]string{}
	ents, err := archivosIdioma.ReadDir("ui/idiomas")
	if err != nil {
		return nil, err
	}
	for _, e := range ents {
		b, err := archivosIdioma.ReadFile("ui/idiomas/" + e.Name())
		if err != nil {
			return nil, err
		}
		m := map[string]string{}
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, err
		}
		textos[strings.TrimSuffix(e.Name(), path.Ext(e.Name()))] = m
	}
	return textos, nil
}

// elegirIdioma respeta lo que la persona eligió en Soplo. Si no ha elegido, usa
// el primer idioma de Windows que exista aquí: "es-CO" y "es-ES" valen como "es".
func elegirIdioma(textos map[string]map[string]string, guardado string, deWindows []string) string {
	if textos[guardado] != nil {
		return guardado
	}
	for _, l := range deWindows {
		l, _, _ = strings.Cut(strings.ToLower(l), "-")
		if textos[l] != nil {
			return l
		}
	}
	return idiomaGeneral
}
