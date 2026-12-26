//go:build windows
// +build windows

package edge

// Añadido por Soplo a la copia de go-webview2: una implementación mínima de
// ICoreWebView2EnvironmentOptions para pasar argumentos al navegador. La
// variable de entorno equivalente no siempre se respeta.

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

type opcionesVtbl struct {
	_IUnknownVtbl
	GetAdditionalBrowserArguments             ComProc
	PutAdditionalBrowserArguments             ComProc
	GetLanguage                               ComProc
	PutLanguage                               ComProc
	GetTargetCompatibleBrowserVersion         ComProc
	PutTargetCompatibleBrowserVersion         ComProc
	GetAllowSingleSignOnUsingOSPrimaryAccount ComProc
	PutAllowSingleSignOnUsingOSPrimaryAccount ComProc
}

type opciones struct {
	vtbl       *opcionesVtbl
	argumentos string
}

const (
	eNoInterface = 0x80004002
	ePointer     = 0x80004003
	eOutOfMemory = 0x8007000E
)

var (
	iidIUnknown = windows.GUID{Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidOpciones = windows.GUID{Data1: 0x2FDE08A8, Data2: 0x1E9A, Data3: 0x4766, Data4: [8]byte{0x8C, 0x05, 0x95, 0xA9, 0xCE, 0xB9, 0xD1, 0xC5}}

	coTaskMemAlloc = windows.NewLazySystemDLL("ole32.dll").NewProc("CoTaskMemAlloc")

	// Se guarda aquí porque el navegador conserva el puntero.
	opcionesVivas []*opciones
)

// devolverTexto copia s en memoria de COM; quien llama la libera.
func devolverTexto(s string, salida **uint16) uintptr {
	if salida == nil {
		return ePointer
	}
	u, err := windows.UTF16FromString(s)
	if err != nil {
		return ePointer
	}
	n := uintptr(len(u)) * 2
	p, _, _ := coTaskMemAlloc.Call(n)
	if p == 0 {
		return eOutOfMemory
	}
	destino := *(**uint16)(unsafe.Pointer(&p))
	copy(unsafe.Slice(destino, len(u)), u)
	*salida = destino
	return 0
}

var opcionesFn = opcionesVtbl{
	_IUnknownVtbl{
		NewComProc(func(o *opciones, iid *windows.GUID, salida **opciones) uintptr {
			if salida == nil {
				return ePointer
			}
			if iid != nil && (*iid == iidIUnknown || *iid == iidOpciones) {
				*salida = o
				return 0
			}
			*salida = nil
			return eNoInterface
		}),
		NewComProc(func(o *opciones) uintptr { return 1 }),
		NewComProc(func(o *opciones) uintptr { return 1 }),
	},
	NewComProc(func(o *opciones, s **uint16) uintptr { return devolverTexto(o.argumentos, s) }),
	NewComProc(func(o *opciones, s *uint16) uintptr { return 0 }),
	NewComProc(func(o *opciones, s **uint16) uintptr { return devolverTexto("", s) }),
	NewComProc(func(o *opciones, s *uint16) uintptr { return 0 }),
	NewComProc(func(o *opciones, s **uint16) uintptr { return devolverTexto("86.0.616.0", s) }),
	NewComProc(func(o *opciones, s *uint16) uintptr { return 0 }),
	NewComProc(func(o *opciones, b *int32) uintptr {
		if b == nil {
			return ePointer
		}
		*b = 0
		return 0
	}),
	NewComProc(func(o *opciones, b uintptr) uintptr { return 0 }),
}

func nuevasOpciones(argumentos string) uintptr {
	if argumentos == "" {
		return 0
	}
	o := &opciones{&opcionesFn, argumentos}
	opcionesVivas = append(opcionesVivas, o)
	return uintptr(unsafe.Pointer(o))
}
