package main

import (
	"os"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func esEnlace(i os.FileInfo) bool {
	d, ok := i.Sys().(*syscall.Win32FileAttributeData)
	return !ok || d.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// masReciente mira creación y modificación: un instalador puede extraer hoy
// archivos con fecha de hace años.
func masReciente(i os.FileInfo) time.Time {
	m := i.ModTime()
	if d, ok := i.Sys().(*syscall.Win32FileAttributeData); ok {
		if c := time.Unix(0, d.CreationTime.Nanoseconds()); c.After(m) {
			return c
		}
	}
	return m
}

// RemoveDirectory falla si la carpeta tiene algo dentro, que es lo que se busca.
func quitarCarpetaVacia(p string) {
	if u, err := windows.UTF16PtrFromString(p); err == nil {
		windows.RemoveDirectory(u)
	}
}

func rutasDelUsuario() (r Rutas, err error) {
	if r.Local, err = windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0); err != nil {
		return
	}
	if r.Roaming, err = windows.KnownFolderPath(windows.FOLDERID_RoamingAppData, 0); err != nil {
		return
	}
	r.Windows, err = windows.KnownFolderPath(windows.FOLDERID_Windows, 0)
	return
}

type infoPapelera struct {
	tam    uint32
	bytes  int64
	cuenta int64
}

func papelera() (int64, int) {
	var i infoPapelera
	i.tam = uint32(unsafe.Sizeof(i))
	if h, _, _ := shell32.NewProc("SHQueryRecycleBinW").Call(0, uintptr(unsafe.Pointer(&i))); int32(h) < 0 {
		return 0, 0
	}
	return i.bytes, int(i.cuenta)
}

func vaciarPapelera() {
	shell32.NewProc("SHEmptyRecycleBinW").Call(0, 0, 1|2|4) // sin preguntar, sin progreso, sin sonido
}

func memoria() evento {
	var m struct {
		tam, uso                             uint32
		total, libre, tp, lp, tv, lv, extend uint64
	}
	m.tam = uint32(unsafe.Sizeof(m))
	kernel32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m)))
	unidad := "C:"
	if w, err := windows.GetSystemWindowsDirectory(); err == nil && len(w) > 1 {
		unidad = w[:2]
	}
	var libre, total uint64
	u, _ := windows.UTF16PtrFromString(unidad + `\`)
	windows.GetDiskFreeSpaceEx(u, &libre, &total, nil)
	return evento{"t": "mem", "total": m.total, "free": m.libre, "dt": total, "df": libre, "dn": unidad}
}
