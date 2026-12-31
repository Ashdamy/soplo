//go:build windows

// Soplo: limpiador de disco y memoria para Windows.
package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

//go:embed ui/index.html
var pagina string

func aviso(texto string) {
	t, _ := windows.UTF16PtrFromString(texto)
	c, _ := windows.UTF16PtrFromString("Soplo")
	windows.MessageBox(0, t, c, windows.MB_OK|windows.MB_ICONINFORMATION)
}

// La ventana es solo una página local. Se le corta la red al componente de
// Microsoft que la dibuja, porque si no se conecta por su cuenta.
const argumentosSinRed = `--host-resolver-rules="MAP * ~NOTFOUND" --no-proxy-server --disable-background-networking --disable-component-update --disable-domain-reliability --disable-sync --no-pings`

func main() {
	runtime.LockOSThread() // la ventana vive en este hilo

	textos, err := cargarTextos()
	if err != nil {
		panic(err) // van dentro del programa: solo falla si se compiló mal
	}
	rutas, errRutas := rutasDelUsuario()
	guardado := ""
	if errRutas == nil {
		guardado = idiomaGuardado(rutas)
	}
	idioma := elegirIdioma(textos, guardado, idiomasDeWindows())
	t := textos[idioma]

	// Una sola copia abierta a la vez.
	n, _ := windows.UTF16PtrFromString(`Local\SoploLimpiador`)
	if _, err := windows.CreateMutex(nil, false, n); err == windows.ERROR_ALREADY_EXISTS {
		aviso(t["aviso_abierto"])
		return
	}

	if errRutas != nil {
		aviso(t["aviso_carpetas"])
		return
	}
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		aviso(t["aviso_webview"])
		return
	}

	an, al, esc := tamanoVentana(1140, 840)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus:  true,
		Argumentos: argumentosSinRed,
		DataPath:   filepath.Join(rutas.Local, "Soplo", "WebView2"),
		WindowOptions: webview2.WindowOptions{
			Title: "Soplo", Width: an, Height: al, IconId: 1, Center: true,
		},
	})
	if w == nil {
		aviso(t["aviso_ventana"])
		os.Exit(1)
	}
	w.SetSize(int(420*esc), int(560*esc), webview2.HintMin)

	var pendientes atomic.Int64
	enviar := func(e any) {
		b, err := json.Marshal(e) // json.Marshal escapa <, > y &
		if err == nil {
			pendientes.Add(1)
			w.Dispatch(func() { pendientes.Add(-1); w.Eval("window.recibir(" + string(b) + ")") })
		}
	}
	// Mientras se arrastra la ventana, Windows descarta los avisos al hilo y los
	// mensajes quedan en cola. Este toque los entrega al soltarla.
	go func() {
		for range time.Tick(300 * time.Millisecond) {
			if pendientes.Load() > 0 {
				w.Dispatch(func() {})
			}
		}
	}()
	var ocupado atomic.Bool
	// La página solo puede pedir escanear, limpiar y cambiar de idioma; nunca manda rutas.
	lanzar := func(f func()) bool {
		if !ocupado.CompareAndSwap(false, true) {
			return false
		}
		go func() {
			defer func() {
				r := recover()
				ocupado.Store(false)
				if r != nil {
					enviar(map[string]any{"t": "error"})
				}
			}()
			f()
		}()
		return true
	}
	w.Bind("soploEscanear", func() bool { return lanzar(func() { escanear(rutas, enviar) }) })
	w.Bind("soploLimpiar", func(p Pedido) bool { return lanzar(func() { limpiar(rutas, p, enviar) }) })
	w.Bind("soploIdioma", func(l string) {
		if textos[l] != nil { // solo se guarda un idioma que exista
			guardarIdioma(rutas, l)
		}
	})
	inicio, _ := json.Marshal(map[string]any{"idioma": idioma, "textos": textos})
	w.Init("window.SOPLO=" + string(inicio))
	w.SetHtml(pagina)
	w.Run()
	w.Destroy()
}

func tamanoVentana(an, al float64) (uint, uint, float64) {
	esc := 1.0
	if p := user32.NewProc("GetDpiForSystem"); p.Find() == nil {
		if d, _, _ := p.Call(); d > 0 {
			esc = float64(d) / 96
		}
	}
	var r struct{ L, T, R, B int32 }
	user32.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&r)), 0) // área sin la barra de tareas
	an, al = an*esc, al*esc
	if m := float64(r.R-r.L) * .95; m > 0 && an > m {
		an = m
	}
	if m := float64(r.B-r.T) * .95; m > 0 && al > m {
		al = m
	}
	return uint(an), uint(al), esc
}
