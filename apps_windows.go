package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	psapi    = windows.NewLazySystemDLL("psapi.dll")
)

type proceso struct {
	pid    uint32
	creado int64
}

type app struct {
	id, nombre, ruta           string
	procs                      []proceso
	memoria                    int64
	ventana, tienda, protegida bool
}

// Nunca se cierran, estén donde estén instalados.
var nombresProtegidos = regexp.MustCompile(`^(explorer|dwm|msedgewebview2|msmpeng|nissrv|securityhealth.*|vmmem.*|onedrive|soplo.*|widget.*|microsoftstartfeedprovider)$`)

// Controladores, utilidades del fabricante y antivirus.
var fabricantesProtegidos = regexp.MustCompile(`(?i)intel|realtek|nvidia|advanced micro|asus|synaptics|\belan|dolby|lenovo|hp inc|hewlett|dell|acer|avast|avg |kaspersky|eset|bitdefender|mcafee|norton|symantec|malwarebytes|sophos|trend micro`)

type crudo struct {
	proceso
	nombre  string
	memoria int64
}

// procesos lee los procesos de la sesión de esta persona.
func procesos() []crudo {
	var sesion uint32
	windows.ProcessIdToSessionId(uint32(os.Getpid()), &sesion)
	n := uint32(1 << 20)
	var buf []uint64 // alineado a 8 bytes
	for range 6 {
		buf = make([]uint64, n/8)
		if err := windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&buf[0]), n, nil); err == nil {
			break
		}
		n *= 2
		buf = nil
	}
	if buf == nil {
		return nil
	}
	var out []crudo
	for p := unsafe.Pointer(&buf[0]); ; {
		s := (*windows.SYSTEM_PROCESS_INFORMATION)(p)
		if s.SessionID == sesion && s.UniqueProcessID > 4 {
			ws := s.WorkingSetPrivateSize // lo mismo que muestra el Administrador de tareas
			if ws <= 0 {
				ws = int64(s.WorkingSetSize)
			}
			out = append(out, crudo{proceso{uint32(s.UniqueProcessID), s.CreateTime}, s.ImageName.String(), ws})
		}
		if s.NextEntryOffset == 0 {
			return out
		}
		p = unsafe.Add(p, s.NextEntryOffset)
	}
}

func listarApps() []*app {
	dirWin, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return nil // sin saber dónde está Windows no se ofrece cerrar nada
	}
	dirWin = strings.ToLower(filepath.Clean(dirWin)) + `\`
	tieneVentana := map[uint32]bool{}
	for _, v := range ventanas() {
		tieneVentana[v.pid] = true
	}
	padre := uint32(os.Getppid())
	porID := map[string]*app{}
	var out []*app
	for _, c := range procesos() {
		id := strings.ToLower(strings.TrimSuffix(strings.ToLower(c.nombre), ".exe"))
		a := porID[id]
		if a == nil {
			a = &app{id: id, nombre: strings.TrimSuffix(c.nombre, ".exe")}
			porID[id] = a
			out = append(out, a)
		}
		a.procs = append(a.procs, c.proceso)
		a.memoria += c.memoria
		a.ventana = a.ventana || tieneVentana[c.pid]
		ruta, critico := detalle(c.pid)
		min := strings.ToLower(ruta)
		// Si no se puede saber qué es, se protege.
		if ruta == "" || critico || strings.HasPrefix(min, dirWin) || strings.Contains(min, `\windows defender\`) || c.pid == padre || c.pid == uint32(os.Getpid()) || nombresProtegidos.MatchString(id) {
			a.protegida = true
		}
		if a.ruta == "" {
			a.ruta = ruta
		}
		a.tienda = a.tienda || strings.Contains(min, `\windowsapps\`)
	}
	for _, a := range out {
		if a.protegida {
			continue
		}
		desc, empresa := version(a.ruta)
		if desc != "" && len([]rune(desc)) < 60 {
			a.nombre = desc
		}
		a.protegida = fabricantesProtegidos.MatchString(empresa)
	}
	return out
}

func detalle(pid uint32) (ruta string, critico bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(h)
	b := make([]uint16, 32768)
	n := uint32(len(b))
	if windows.QueryFullProcessImageName(h, 0, &b[0], &n) != nil {
		return "", false
	}
	var c int32
	if f := kernel32.NewProc("IsProcessCritical"); f.Find() == nil {
		f.Call(uintptr(h), uintptr(unsafe.Pointer(&c)))
	}
	return windows.UTF16ToString(b[:n]), c != 0
}

func version(ruta string) (desc, empresa string) {
	n, err := windows.GetFileVersionInfoSize(ruta, nil)
	if err != nil || n == 0 {
		return
	}
	b := make([]byte, n)
	if windows.GetFileVersionInfo(ruta, 0, n, unsafe.Pointer(&b[0])) != nil {
		return
	}
	var t *[2]uint16
	var l uint32
	if windows.VerQueryValue(unsafe.Pointer(&b[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&t), &l) != nil || l < 4 {
		return
	}
	leer := func(k string) string {
		var p *uint16
		var l uint32
		if windows.VerQueryValue(unsafe.Pointer(&b[0]), fmt.Sprintf(`\StringFileInfo\%04x%04x\%s`, t[0], t[1], k), unsafe.Pointer(&p), &l) != nil || l == 0 {
			return ""
		}
		return strings.TrimSpace(windows.UTF16ToString(unsafe.Slice(p, l)))
	}
	return leer("FileDescription"), leer("CompanyName")
}

type ventana struct {
	h   windows.HWND // la ventana a la que hay que pedirle que se cierre
	pid uint32
	// La app vive dentro de un marco de Windows, como la Calculadora.
	enMarco bool
}

var (
	halladas []ventana    // solo se usa dentro de ventanas(), que nunca corre dos veces a la vez
	marco    windows.HWND // marco que se está recorriendo; mismo cuidado
	cbHija   = syscall.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		// La app de la tienda es dueña de la hija, pero quien atiende la X es el marco.
		var pid uint32
		windows.GetWindowThreadProcessId(h, &pid)
		halladas = append(halladas, ventana{marco, pid, true})
		return 1
	})
	cbVentana = syscall.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		if !windows.IsWindowVisible(h) {
			return 1
		}
		if due, _, _ := user32.NewProc("GetWindow").Call(uintptr(h), 4); due != 0 {
			return 1
		}
		if n, _, _ := user32.NewProc("GetWindowTextLengthW").Call(uintptr(h)); n == 0 {
			return 1
		}
		var tapada uint32
		windows.DwmGetWindowAttribute(h, windows.DWMWA_CLOAKED, unsafe.Pointer(&tapada), 4)
		if tapada == 1 || tapada == 4 { // oculta por la app; 2 es otro escritorio virtual y sí cuenta
			return 1
		}
		var pid uint32
		windows.GetWindowThreadProcessId(h, &pid)
		halladas = append(halladas, ventana{h, pid, false})
		var clase [64]uint16
		windows.GetClassName(h, &clase[0], 64)
		if windows.UTF16ToString(clase[:]) == "ApplicationFrameWindow" { // las apps de la tienda viven dentro de este marco
			marco = h
			windows.EnumChildWindows(h, cbHija, nil)
		}
		return 1
	})
)

func ventanas() []ventana {
	halladas = nil
	windows.EnumWindows(cbVentana, nil)
	return halladas
}

// cerrar devuelve "ok", "pregunta" (sigue con ventana, quizá pide guardar) o "sigue".
func (a *app) cerrar() string {
	enMarco := false
	if a.ventana {
		avisadas := map[windows.HWND]bool{}
		for _, v := range ventanas() {
			for _, p := range a.procs {
				if v.pid == p.pid && !avisadas[v.h] {
					avisadas[v.h] = true
					enMarco = enMarco || v.enMarco
					user32.NewProc("PostMessageW").Call(uintptr(v.h), 0x10, 0, 0) // WM_CLOSE, como pulsar la X
				}
			}
		}
		for range 12 {
			time.Sleep(500 * time.Millisecond)
			if len(a.vivos()) == 0 {
				return "ok"
			}
		}
	}
	// Sin ventana se termina. Las que viven en un marco, al cerrarse, quedan un rato
	// en pausa con todo guardado, y Windows cuenta con que se las pueda terminar.
	if !a.ventana || enMarco && !conVentana(a.vivos()) {
		for _, p := range a.vivos() {
			if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, p.pid); err == nil {
				var c, x windows.Filetime
				if windows.GetProcessTimes(h, &c, &x, &x, &x) == nil && int64(c.HighDateTime)<<32|int64(c.LowDateTime) == p.creado {
					windows.TerminateProcess(h, 0)
					windows.WaitForSingleObject(h, 3000)
				}
				windows.CloseHandle(h)
			}
		}
	}
	vivos := a.vivos()
	if len(vivos) == 0 {
		return "ok"
	}
	if conVentana(vivos) {
		return "pregunta"
	}
	return "sigue"
}

func conVentana(ps []proceso) bool {
	for _, v := range ventanas() {
		for _, p := range ps {
			if v.pid == p.pid {
				return true
			}
		}
	}
	return false
}

// vivos compara también la hora de creación, porque Windows recicla los números de proceso.
func (a *app) vivos() (out []proceso) {
	ahora := map[proceso]bool{}
	for _, c := range procesos() {
		ahora[c.proceso] = true
	}
	for _, p := range a.procs {
		if ahora[p] {
			out = append(out, p)
		}
	}
	return
}

func (a *app) compactar() {
	for _, p := range a.procs {
		if h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, p.pid); err == nil {
			psapi.NewProc("EmptyWorkingSet").Call(uintptr(h))
			windows.CloseHandle(h)
		}
	}
}
