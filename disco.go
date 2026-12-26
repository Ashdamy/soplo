package main

import (
	"os"
	"path/filepath"
	"time"
)

// Rutas son las carpetas base que informa Windows. Todo lo que Soplo borra
// cuelga de aquí y de los patrones fijos de este archivo.
type Rutas struct{ Local, Roaming, Windows string }

type grupo struct {
	base        func(Rutas) string
	patrones    []string
	solo        string // si no está vacío, borra solo archivos con este patrón y no entra en subcarpetas
	antiguedad  time.Duration
	app, nombre string // app dueña de la caché: si está abierta, no se toca
}

func local(r Rutas) string   { return r.Local }
func roaming(r Rutas) string { return r.Roaming }
func win(r Rutas) string     { return r.Windows }

func chromium(app, nombre, dir string) grupo {
	return grupo{base: local, app: app, nombre: nombre, patrones: []string{
		dir + `/*/Cache`, dir + `/*/Code Cache`, dir + `/*/GPUCache`,
	}}
}
func electron(app, nombre, dir string) grupo {
	return grupo{base: roaming, app: app, nombre: nombre, patrones: []string{
		dir + `/Cache`, dir + `/Code Cache`, dir + `/GPUCache`,
	}}
}

var ordenCategorias = []string{"temp", "wtemp", "nav", "apps", "thumbs", "dumps", "gpu", "dev", "bin"}

var categorias = map[string][]grupo{
	"temp":  {{base: local, patrones: []string{"Temp"}, antiguedad: 24 * time.Hour}},
	"wtemp": {{base: win, patrones: []string{"Temp"}, antiguedad: 24 * time.Hour}},
	"nav": {
		chromium("chrome", "Chrome", "Google/Chrome/User Data"),
		chromium("msedge", "Edge", "Microsoft/Edge/User Data"),
		chromium("brave", "Brave", "BraveSoftware/Brave-Browser/User Data"),
		chromium("opera", "Opera", "Opera Software"),
		chromium("opera", "Opera", "Opera Software/Opera Stable"),
		chromium("opera", "Opera", "Opera Software/Opera GX Stable"),
		{base: local, app: "firefox", nombre: "Firefox", patrones: []string{"Mozilla/Firefox/Profiles/*/cache2"}},
	},
	"apps": {
		electron("discord", "Discord", "discord"),
		electron("code", "VS Code", "Code"),
		electron("slack", "Slack", "Slack"),
	},
	"thumbs": {{base: local, patrones: []string{"Microsoft/Windows/Explorer"}, solo: "thumbcache_*.db"}},
	"dumps":  {{base: local, patrones: []string{"CrashDumps", "Microsoft/Windows/WER/ReportArchive", "Microsoft/Windows/WER/ReportQueue"}}},
	"gpu":    {{base: local, patrones: []string{"D3DSCache", "NVIDIA/DXCache", "AMD/DxCache"}}},
	"dev":    {{base: local, patrones: []string{"npm-cache/_cacache", "pip/Cache"}}},
}

func (g grupo) carpetas(r Rutas) []string {
	b := g.base(r)
	if !filepath.IsAbs(b) || len(b) < 4 {
		return nil
	}
	var out []string
	for _, p := range g.patrones {
		m, _ := filepath.Glob(filepath.Join(b, filepath.FromSlash(p)))
		for _, c := range m {
			if i, err := os.Lstat(c); err == nil && i.IsDir() && !esEnlace(i) {
				out = append(out, c)
			}
		}
	}
	return out
}

// Resultado cuenta lo encontrado o lo borrado.
type Resultado struct {
	Bytes              int64
	Archivos, Omitidos int
}

func (a *Resultado) sumar(b Resultado) {
	a.Bytes += b.Bytes
	a.Archivos += b.Archivos
	a.Omitidos += b.Omitidos
}

// recorrer mide una carpeta o borra su contenido. Nunca sigue enlaces ni
// uniones y nunca borra la carpeta raíz.
func recorrer(raiz string, g grupo, borrar bool, ahora time.Time) (r Resultado) {
	ents, err := os.ReadDir(raiz)
	if err != nil {
		return
	}
	for _, e := range ents {
		i, err := e.Info()
		if err != nil || esEnlace(i) {
			continue
		}
		p := filepath.Join(raiz, e.Name())
		viejo := g.antiguedad == 0 || ahora.Sub(masReciente(i)) > g.antiguedad
		switch {
		case i.IsDir():
			if g.solo == "" {
				r.sumar(recorrer(p, g, borrar, ahora))
				if borrar && viejo {
					quitarCarpetaVacia(p)
				}
			}
		case i.Mode().IsRegular() && viejo:
			if g.solo != "" {
				if ok, _ := filepath.Match(g.solo, e.Name()); !ok {
					continue
				}
			}
			if borrar {
				if os.Remove(p) != nil {
					r.Omitidos++
					continue
				}
			}
			r.Archivos++
			r.Bytes += i.Size()
		}
	}
	return
}
