# Soplo

Limpiador de disco y memoria para Windows. La basura del disco son pelusas y las apps que gastan RAM son chips: tocas lo que se va, confirmas y listo.

![Pantalla de Soplo con datos de ejemplo](recursos/captura.png)

## Descargar

Baja `Soplo.exe` desde [Releases](../../releases/latest) y ábrelo. No se instala.

- Windows 10 u 11 de 64 bits.
- Usa Microsoft Edge WebView2. Windows 11 ya lo trae; si falta, Soplo te avisa.
- El programa no tiene firma digital, así que Windows puede mostrar "Windows protegió su PC". Si prefieres no confiar en el `.exe`, compílalo tú con los pasos de abajo.

## Qué borra

| Pelusa | Carpeta | Viene marcada |
|---|---|---|
| Sobras de tus apps | `%LOCALAPPDATA%\Temp`, con más de 24 horas | Sí |
| Sobras de Windows | `C:\Windows\Temp`, con más de 24 horas | Sí |
| Caché del navegador | Chrome, Edge, Brave, Opera y Firefox | Sí |
| Caché de Discord, VS Code y Slack | Solo sus carpetas de caché | Sí |
| Miniaturas de fotos | `thumbcache_*.db` del Explorador | Sí |
| Informes de errores | `CrashDumps` y `WER` | Sí |
| Caché de juegos | DirectX, NVIDIA y AMD | No |
| Descargas de npm y pip | `npm-cache\_cacache` y `pip\Cache` | No |
| Papelera | Papelera de reciclaje | No |

**Lo borrado no pasa por la papelera y no se puede recuperar.**

## Qué no toca

- Contraseñas, historial, sesiones ni documentos.
- La caché de un navegador, Discord, VS Code o Slack si está abierto, salvo que también lo marques para cerrar.
- Enlaces y uniones de carpetas: nunca los sigue.
- Procesos de Windows, controladores y los antivirus más comunes: están protegidos y no se ofrecen para cerrar.

Las apps con ventana se cierran como si pulsaras la X, así pueden pedirte que guardes. Las que corren sin ventana se cierran de golpe. Soplo no se conecta a internet ni envía datos.

## Sobre la memoria

Cerrar apps es lo que libera RAM de verdad. La opción "Compactar" solo baja el consumo un rato, porque las apps vuelven a pedir esa memoria. Viene apagada.

## Compilar

Necesitas [Go](https://go.dev/dl/) 1.26 o más nuevo. Las librerías ya están en `terceros/`.

```powershell
go test .
go build -trimpath -ldflags "-s -w -H windowsgui" -o Soplo.exe .
```

## Cómo está hecho

| Archivo | Qué hace |
|---|---|
| `main.go` | Abre la ventana y conecta la página con el motor |
| `trabajo.go` | Los dos trabajos: escanear y limpiar |
| `disco.go` | La lista fija de carpetas y el borrado |
| `apps_windows.go` | Procesos, ventanas y protecciones |
| `ui/index.html` | Todo el diseño |

La página nunca le manda rutas al motor, solo nombres de categorías y de apps.

`terceros/` incluye [go-webview2](https://github.com/jchv/go-webview2), [go-winloader](https://github.com/jchv/go-winloader) y [golang.org/x/sys](https://github.com/golang/sys), cada uno con su licencia. La letra es [Barlow](https://github.com/jpt/barlow), con licencia OFL.

## Licencia

[MIT](LICENSE). Puedes usarlo, modificarlo y compartirlo si mantienes el aviso de autoría. Lo que hay en `terceros/` conserva su propia licencia.
