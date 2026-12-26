package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func poner(t *testing.T, partes ...string) string {
	t.Helper()
	p := filepath.Join(partes...)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("hola"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}
func existe(p string) bool { _, e := os.Lstat(p); return e == nil }

func TestBorradoSoloTocaLoSuyo(t *testing.T) {
	b := t.TempDir()
	r := Rutas{Local: filepath.Join(b, "Local"), Roaming: filepath.Join(b, "Roaming"), Windows: filepath.Join(b, "Win")}
	perfil := filepath.Join(r.Local, "Google", "Chrome", "User Data", "Default")
	cache := poner(t, perfil, "Cache", "sub", "f")
	claves := poner(t, perfil, "Login Data")
	mini := poner(t, r.Local, "Microsoft", "Windows", "Explorer", "thumbcache_1.db")
	otro := poner(t, r.Local, "Microsoft", "Windows", "Explorer", "otro.db")
	doc := poner(t, b, "Documentos", "tesis.txt")
	nuevo := poner(t, r.Local, "Temp", "a", "reciente")
	// una unión dentro de la caché hacia los documentos
	union := filepath.Join(perfil, "Cache", "union")
	if err := exec.Command("cmd", "/c", "mklink", "/J", union, filepath.Dir(doc)).Run(); err != nil {
		if err := os.Symlink(filepath.Dir(doc), union); err != nil {
			t.Log("sin uniones en este equipo:", err)
		}
	}
	limpiar := func(id string, ahora time.Time) (x Resultado) {
		for _, g := range categorias[id] {
			for _, c := range g.carpetas(r) {
				x.sumar(recorrer(c, g, true, ahora))
			}
		}
		return
	}
	if x := limpiar("nav", time.Now()); x.Archivos != 1 || x.Bytes != 4 {
		t.Errorf("navegador: %+v", x)
	}
	limpiar("thumbs", time.Now())
	limpiar("temp", time.Now())
	if existe(cache) || existe(mini) {
		t.Error("quedó caché sin borrar")
	}
	for _, p := range []string{claves, otro, doc, nuevo, filepath.Join(perfil, "Cache")} {
		if !existe(p) {
			t.Error("borró de más:", p)
		}
	}
	limpiar("temp", time.Now().Add(25*time.Hour))
	if existe(nuevo) || existe(filepath.Dir(nuevo)) || !existe(filepath.Join(r.Local, "Temp")) {
		t.Error("temporales viejos mal borrados")
	}
}

func TestSinRutasNoHaceNada(t *testing.T) {
	for id, gs := range categorias {
		for _, g := range gs {
			if c := g.carpetas(Rutas{}); len(c) > 0 {
				t.Error(id, c)
			}
		}
	}
}

func TestCerrarProceso(t *testing.T) {
	// Una copia de este mismo programa de pruebas, dormida, con otro nombre.
	if os.Getenv("SOPLO_DORMIR") != "" {
		time.Sleep(time.Minute)
		return
	}
	yo, _ := os.Executable()
	d, err := os.ReadFile(yo)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "durmiente.exe")
	os.WriteFile(p, d, 0o755)
	c := exec.Command(p, "-test.run=TestCerrarProceso")
	c.Env = append(os.Environ(), "SOPLO_DORMIR=1")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	go c.Wait()
	time.Sleep(time.Second)
	var a *app
	for _, x := range listarApps() {
		t.Logf("%+v", *x)
		if x.id == "durmiente" {
			a = x
		}
		if x.id == "explorer" && !x.protegida {
			t.Error("explorer sin proteger")
		}
	}
	if a == nil || a.protegida || a.memoria == 0 {
		t.Fatalf("no lo encontré bien: %+v", a)
	}
	a.compactar()
	if r := a.cerrar(); r != "ok" {
		t.Error("cerrar:", r)
	}
	m := memoria()
	t.Log(m)
	if m["total"].(uint64) == 0 || m["dt"].(uint64) == 0 {
		t.Error("memoria o disco en cero")
	}
	t.Log(papelera())
}
