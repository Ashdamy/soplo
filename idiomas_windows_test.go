package main

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func textosDePrueba(t *testing.T) map[string]map[string]string {
	textos, err := cargarTextos()
	if err != nil {
		t.Fatal(err)
	}
	return textos
}

// Un idioma nuevo tiene que traer los mismos textos y los mismos huecos que es.json.
func TestIdiomasCompletos(t *testing.T) {
	textos := textosDePrueba(t)
	hueco := regexp.MustCompile(`\{\w+\}`)
	huecos := func(s string) []string { h := hueco.FindAllString(s, -1); slices.Sort(h); return h }
	for l, m := range textos {
		for k, es := range textos["es"] {
			s, ok := m[k]
			if !ok || strings.TrimSpace(s) == "" {
				t.Errorf("%s: falta %q", l, k)
			} else if !slices.Equal(huecos(es), huecos(s)) {
				t.Errorf("%s: %q debe tener %v y tiene %v", l, k, huecos(es), huecos(s))
			}
			if strings.ContainsAny(s, "<>`") {
				t.Errorf("%s: %q no puede llevar < > ni `", l, k)
			}
		}
		for k := range m {
			if _, ok := textos["es"][k]; !ok {
				t.Errorf("%s: %q no existe en es.json", l, k)
			}
		}
	}
}

func TestLaPaginaNoPideTextosQueNoExisten(t *testing.T) {
	es := textosDePrueba(t)["es"]
	pedidos := []string{"app_1", "app_n", "archivo_1", "archivo_n"}
	for _, m := range regexp.MustCompile(`\bT\('(\w+)'[,)]|data-ta?="(\w+)"`).FindAllStringSubmatch(pagina, -1) {
		pedidos = append(pedidos, m[1]+m[2])
	}
	for _, id := range ordenCategorias {
		pedidos = append(pedidos, "cat_"+id, "cat_"+id+"_que", "cat_"+id+"_borrar")
	}
	if len(pedidos) < 80 {
		t.Fatalf("solo encontré %d textos en la página", len(pedidos))
	}
	for _, k := range pedidos {
		if es[k] == "" {
			t.Errorf("la página pide %q y no existe", k)
		}
	}
}

func TestElegirIdioma(t *testing.T) {
	textos := textosDePrueba(t)
	for _, c := range []struct {
		guardado string
		windows  []string
		quiero   string
	}{
		{"", []string{"es-CO", "en-US"}, "es"},
		{"", []string{"es-ES"}, "es"},
		{"", []string{"es-419"}, "es"},
		{"", []string{"en-GB", "es-CO"}, "en"},
		{"", []string{"de-DE"}, "en"},
		{"", nil, "en"},
		{"en", []string{"es-CO"}, "en"}, // lo elegido a mano manda
		{"es", []string{"en-US"}, "es"},
		{`..\..\algo`, []string{"es-CO"}, "es"}, // un archivo dañado no rompe nada
	} {
		if l := elegirIdioma(textos, c.guardado, c.windows); l != c.quiero {
			t.Errorf("guardado %q, Windows %v: dio %q, quería %q", c.guardado, c.windows, l, c.quiero)
		}
	}
}

func TestIdiomaDeEsteWindows(t *testing.T) {
	l := idiomasDeWindows()
	t.Logf("Windows está en %v, Soplo abriría en %q", l, elegirIdioma(textosDePrueba(t), "", l))
	if len(l) == 0 && os.Getenv("CI") != "" {
		t.Error("Windows no entregó su idioma")
	}
}

func TestGuardarIdioma(t *testing.T) {
	r := Rutas{Local: t.TempDir()}
	if l := idiomaGuardado(r); l != "" {
		t.Fatalf("sin archivo debía dar vacío, dio %q", l)
	}
	guardarIdioma(r, "en")
	if l := idiomaGuardado(r); l != "en" {
		t.Fatalf("guardé en y leí %q", l)
	}
}
