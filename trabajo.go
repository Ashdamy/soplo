//go:build windows

package main

import (
	"slices"
	"strings"
	"time"
)

// Pedido es lo que la persona confirmó en la ventana.
type Pedido struct {
	Categorias []string `json:"categorias"`
	Apps       []string `json:"apps"`
	Compactar  bool     `json:"compactar"`
}

type evento = map[string]any

// enUso dice si una app está abierta. Si Windows no entregó la lista de procesos
// se asume que todas lo están, para no tocar la caché de una app en uso.
func enUso(apps []*app) func(string) bool {
	m := map[string]bool{}
	for _, a := range apps {
		m[a.id] = true
	}
	return func(id string) bool { return len(m) == 0 || m[id] }
}

func escanear(r Rutas, enviar func(any)) {
	enviar(memoria())
	apps := listarApps()
	abierta := enUso(apps)
	for _, id := range ordenCategorias {
		enviar(evento{"t": "inicio", "id": id})
		if id == "bin" {
			b, n := papelera()
			enviar(evento{"t": "cat", "id": id, "partes": []evento{{"b": b, "n": n}}})
			continue
		}
		partes := []evento{}
		for _, g := range categorias[id] {
			var tot Resultado
			for _, c := range g.carpetas(r) {
				tot.sumar(recorrer(c, g, false, time.Now()))
			}
			p := evento{"b": tot.Bytes, "n": tot.Archivos}
			if g.app != "" && abierta(g.app) {
				p["app"], p["nombre"] = g.app, g.nombre
			}
			partes = append(partes, p)
		}
		enviar(evento{"t": "cat", "id": id, "partes": partes})
	}
	for _, a := range apps {
		if !a.protegida {
			enviar(evento{"t": "app", "id": a.id, "n": a.nombre, "k": len(a.procs), "ws": a.memoria, "win": a.ventana, "store": a.tienda})
		}
	}
	enviar(evento{"t": "fin"})
}

func limpiar(r Rutas, p Pedido, enviar func(any)) {
	// Se vuelve a leer todo: lo que se vio al escanear pudo cambiar.
	if len(p.Apps) > 0 || p.Compactar {
		for _, a := range listarApps() {
			if a.protegida {
				continue
			}
			if slices.Contains(p.Apps, a.id) {
				enviar(evento{"t": "cierre", "id": a.id, "r": a.cerrar()})
			} else if p.Compactar && !a.ventana {
				a.compactar()
			}
		}
	}
	abierta := enUso(listarApps())
	for _, id := range ordenCategorias {
		if !slices.Contains(p.Categorias, id) {
			continue
		}
		enviar(evento{"t": "inicio", "id": id})
		if id == "bin" {
			b, n := papelera()
			vaciarPapelera()
			b2, n2 := papelera()
			enviar(evento{"t": "borrado", "id": id, "b": b - b2, "n": n - n2, "s": n2})
			continue
		}
		var tot Resultado
		var saltadas []string
		for _, g := range categorias[id] {
			if g.app != "" && abierta(g.app) { // no se toca la caché de una app en uso
				if !slices.Contains(saltadas, g.nombre) {
					saltadas = append(saltadas, g.nombre)
				}
				continue
			}
			for _, c := range g.carpetas(r) {
				tot.sumar(recorrer(c, g, true, time.Now()))
			}
		}
		enviar(evento{"t": "borrado", "id": id, "b": tot.Bytes, "n": tot.Archivos, "s": tot.Omitidos, "abiertas": strings.Join(saltadas, ", ")})
	}
	time.Sleep(time.Second) // Windows tarda un momento en devolver la memoria
	enviar(memoria())
	enviar(evento{"t": "fin"})
}
