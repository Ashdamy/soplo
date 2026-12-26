package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func rutasPrueba(t *testing.T) (string, Rutas) {
	// Corchetes, espacios y tildes en la ruta, a propósito.
	b := filepath.Join(t.TempDir(), "José [PC] ñ")
	return b, Rutas{filepath.Join(b, "Local"), filepath.Join(b, "Roaming"), filepath.Join(b, "Win")}
}

func union(t *testing.T, desde, hacia string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(desde), 0o755)
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", desde, hacia).CombinedOutput(); err != nil {
		t.Skip("no se pueden crear uniones aquí: ", string(out))
	}
}

func borrarTodo(r Rutas) (x Resultado) {
	for _, gs := range categorias {
		for _, g := range gs {
			for _, c := range g.carpetas(r) {
				x.sumar(recorrer(c, g, true, time.Now().Add(48*time.Hour)))
			}
		}
	}
	return
}

func TestUnionesEnCualquierTramo(t *testing.T) {
	b, r := rutasPrueba(t)
	fuera := filepath.Join(b, "Fuera")
	guardados := []string{
		poner(t, fuera, "a.txt"), poner(t, fuera, "Cache", "b.txt"),
		poner(t, fuera, "Default", "Cache", "c.txt"), poner(t, fuera, "Chrome", "User Data", "Default", "Cache", "d.txt"),
	}
	union(t, filepath.Join(r.Local, "Google"), fuera)                                            // al principio
	union(t, filepath.Join(r.Local, "Microsoft", "Edge", "User Data"), fuera)                    // en medio
	union(t, filepath.Join(r.Local, "BraveSoftware", "Brave-Browser", "User Data", "P1"), fuera) // en el comodín
	union(t, filepath.Join(r.Roaming, "discord", "Cache"), fuera)                                // al final
	union(t, filepath.Join(r.Local, "Temp"), fuera)                                              // la raíz
	union(t, filepath.Join(r.Local, "CrashDumps", "x", "y"), fuera)                              // dentro
	if x := borrarTodo(r); x.Archivos != 0 {
		t.Errorf("borró %d archivos", x.Archivos)
	}
	for _, p := range guardados {
		if !existe(p) {
			t.Error("siguió un enlace y borró", p)
		}
	}
}

func TestArchivosDificiles(t *testing.T) {
	_, r := rutasPrueba(t)
	tmp := filepath.Join(r.Local, "Temp")
	lectura := poner(t, tmp, "solo lectura.txt")
	os.Chmod(lectura, 0o444)
	raro := poner(t, tmp, "日本語 ñandú 🧹 [1].txt")
	largo := tmp
	for range 12 {
		largo = filepath.Join(largo, strings.Repeat("carpeta", 6))
	}
	profundo := poner(t, largo, "hondo.txt")
	enUso := poner(t, tmp, "d", "en uso.txt")
	u, _ := windows.UTF16PtrFromString(enUso)
	h, err := windows.CreateFile(u, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0) // sin compartir
	if err != nil {
		t.Fatal(err)
	}
	x := borrarTodo(r)
	if x.Archivos != 3 || x.Omitidos != 1 || !existe(enUso) || existe(lectura) || existe(raro) || existe(profundo) {
		t.Errorf("%+v en uso:%v lectura:%v raro:%v profundo:%v", x, existe(enUso), existe(lectura), existe(raro), existe(profundo))
	}
	windows.CloseHandle(h)
	if x := borrarTodo(r); x.Archivos != 1 || existe(enUso) {
		t.Errorf("segunda pasada: %+v", x)
	}
	if x := borrarTodo(r); x != (Resultado{}) {
		t.Errorf("vacío: %+v", x)
	}
}

func TestInstaladorConFechaVieja(t *testing.T) {
	_, r := rutasPrueba(t)
	p := poner(t, r.Local, "Temp", "recien-extraido.dll")
	viejo := time.Now().AddDate(-3, 0, 0)
	os.Chtimes(p, viejo, viejo) // modificado hace años, creado ahora
	g := categorias["temp"][0]
	recorrer(filepath.Join(r.Local, "Temp"), g, true, time.Now())
	if !existe(p) {
		t.Error("borró un archivo creado hoy")
	}
}

func TestPedidosMaliciosos(t *testing.T) {
	b, r := rutasPrueba(t)
	doc := poner(t, b, "tesis.txt")
	var ev []evento
	limpiar(r, Pedido{
		Categorias: []string{`..\..`, `C:\`, "", "*", "documentos", b, "TEMP"},
		Apps:       []string{"explorer", "csrss", "winlogon", "lsass", "svchost", "dwm", "soplo.test", "", "*", `..\x`},
	}, func(e any) { ev = append(ev, e.(evento)) })
	for _, e := range ev {
		if e["t"] == "borrado" || e["t"] == "cierre" {
			t.Error("aceptó", e)
		}
	}
	if !existe(doc) {
		t.Error("borró un documento")
	}
}

func TestSinListaDeProcesosNoBorraCaches(t *testing.T) {
	if !enUso(nil)("chrome") {
		t.Error("sin lista de procesos debe asumir que está abierto")
	}
	f := enUso([]*app{{id: "code"}})
	if f("chrome") || !f("code") {
		t.Error("detección de apps abiertas")
	}
}

func TestCacheDeAppAbierta(t *testing.T) {
	if os.Getenv("SOPLO_DORMIR") != "" {
		time.Sleep(time.Minute)
		return
	}
	_, r := rutasPrueba(t)
	c := poner(t, r.Roaming, "discord", "Cache", "f")
	s := poner(t, r.Roaming, "Slack", "Cache", "f")
	yo, _ := os.Executable()
	d, _ := os.ReadFile(yo)
	exe := filepath.Join(t.TempDir(), "Discord.exe")
	os.WriteFile(exe, d, 0o755)
	p := exec.Command(exe, "-test.run=TestCacheDeAppAbierta")
	p.Env = append(os.Environ(), "SOPLO_DORMIR=1")
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	fin := make(chan struct{})
	go func() { p.Wait(); close(fin) }()
	time.Sleep(time.Second)
	limpiar(r, Pedido{Categorias: []string{"apps"}}, func(any) {})
	if !existe(c) || existe(s) {
		t.Errorf("abierta conservada:%v cerrada borrada:%v", existe(c), !existe(s))
	}
	limpiar(r, Pedido{Categorias: []string{"apps"}, Apps: []string{"discord"}}, func(any) {})
	select {
	case <-fin:
	case <-time.After(5 * time.Second):
		p.Process.Kill()
		t.Error("no cerró la app")
	}
	if existe(c) {
		t.Error("no borró la caché después de cerrar la app")
	}
}

func TestProtegidos(t *testing.T) {
	for _, a := range listarApps() {
		ruta := strings.ToLower(a.ruta)
		if !a.protegida && (ruta == "" || strings.HasPrefix(ruta, `c:\windows\`) || slices.Contains([]string{"explorer", "dwm", "msedgewebview2"}, a.id)) {
			t.Errorf("sin proteger: %s %s", a.id, a.ruta)
		}
	}
}

func TestEscaneoNoCambiaNada(t *testing.T) {
	_, r := rutasPrueba(t)
	var ps []string
	for _, d := range []string{"Temp", "CrashDumps", "D3DSCache"} {
		ps = append(ps, poner(t, r.Local, d, "x", "f"))
	}
	n := 0
	escanear(r, func(any) { n++ })
	for _, p := range ps {
		if !existe(p) {
			t.Error("el escaneo borró", p)
		}
	}
	if n < 10 {
		t.Error("faltan mensajes:", n)
	}
	// y no deja identificadores abiertos
	var a, b uint32
	cuenta := kernel32.NewProc("GetProcessHandleCount")
	leer := func(x *uint32) {
		cuenta.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(x)))
	}
	leer(&a)
	for range 30 {
		listarApps()
	}
	leer(&b)
	if b > a+20 {
		t.Errorf("fuga de identificadores: %d a %d", a, b)
	}
}
