<p align="center">
  <img src="recursos/portada.png" alt="Soplo: mira qué ocupa tu PC con Windows y elige qué se va" width="100%">
</p>

<p align="center">
  <a href="README.md"><img src="https://img.shields.io/badge/Espa%C3%B1ol-1a2ea8?style=for-the-badge" alt="Leer en español" height="34"></a>
  <a href="README.en.md"><img src="https://img.shields.io/badge/Read%20in%20English-555555?style=for-the-badge" alt="Read in English" height="34"></a>
</p>

<p align="center">
  <a href="../../actions/workflows/compilar.yml"><img src="../../actions/workflows/compilar.yml/badge.svg?branch=main" alt="Estado de la compilación"></a>
  <img src="https://img.shields.io/badge/Windows-10%20y%2011-1a2ea8" alt="Windows 10 y 11">
  <img src="https://img.shields.io/badge/hecho%20con-Go-4b63f0" alt="Hecho con Go">
  <a href="LICENSE"><img src="https://img.shields.io/badge/licencia-MIT-efe6d4" alt="Licencia MIT"></a>
</p>

<p align="center">
  <b>Un limpiador de disco y memoria para Windows que se entiende sin saber de computadores.</b><br>
  Gratis, de código abierto y sin conexión a internet.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Descargar Soplo.exe</b></a> ·
  <a href="#cómo-funciona">Cómo funciona</a> ·
  <a href="#qué-borra-exactamente">Qué borra</a> ·
  <a href="#preguntas-frecuentes">Preguntas</a>
</p>

![Soplo escanea, muestra la basura como pelusas y la borra después de confirmar](recursos/demo.gif)

<p align="center"><sub>Demostración con datos de ejemplo.</sub></p>

## Por qué existe

Muchos limpiadores muestran listas técnicas y un botón que no explica qué va a pasar. Soplo dibuja tu PC por dentro: la basura del disco son **pelusas** y las apps que gastan memoria son **chips**. Tocas uno, lees qué es y qué pasa si lo quitas, y decides.

- **Claro.** Cada elemento se explica en una frase, sin tecnicismos.
- **Con tu permiso.** Siempre ves la lista completa antes de borrar o cerrar algo.
- **Privado.** No se conecta a internet, no pide cuenta y no envía datos.
- **Ligero.** Es un solo archivo de unos 4 MB que no se instala.
- **En tu idioma.** Se abre en español o en inglés según tu Windows, y puedes cambiarlo desde la ventana.

## Cómo funciona

1. **Escanea.** Soplo mide tus cachés, archivos temporales y apps abiertas. Todavía no toca nada.
2. **Elige.** Lo recomendado viene marcado. Las pelusas despiertas se van y las dormidas se quedan.
3. **Sopla.** Revisas la lista, confirmas y ves cuánto espacio y memoria recuperaste.

| Disco | Memoria |
|---|---|
| ![Pelusas de distintos tamaños según lo que ocupa cada tipo de archivo](recursos/disco.png) | ![Chips con las apps que usan memoria](recursos/memoria.png) |

## Descarga

1. Baja `Soplo.exe` desde [la última versión](../../releases/latest).
2. Ábrelo y pulsa **Escanear mi PC**.

Necesitas Windows 10 u 11 de 64 bits. Soplo usa Microsoft Edge WebView2, que Windows 11 ya trae; si falta, te avisa.

> [!NOTE]
> Soplo aún no tiene firma digital, así que Windows puede mostrar "Windows protegió su PC". Para abrirlo, pulsa **Más información** y luego **Ejecutar de todas formas**. Si prefieres no confiar en el `.exe`, puedes [compilarlo tú](#compilar-desde-el-código).

## Qué borra exactamente

| Pelusa | Qué incluye | Viene marcada |
|---|---|:---:|
| Sobras de tus apps | `%LOCALAPPDATA%\Temp`, solo con más de 24 horas | Sí |
| Sobras de Windows | `C:\Windows\Temp`, solo con más de 24 horas | Sí |
| Caché del navegador | Chrome, Edge, Brave, Opera y Firefox | Sí |
| Caché de apps | Discord, VS Code y Slack | Sí |
| Miniaturas de fotos | `thumbcache_*.db` del Explorador | Sí |
| Informes de errores | `CrashDumps` y `WER` | Sí |
| Caché de juegos | DirectX, NVIDIA y AMD | No |
| Descargas de npm y pip | `npm-cache\_cacache` y `pip\Cache` | No |
| Papelera | Papelera de reciclaje | No |

> [!WARNING]
> Lo que borra Soplo no pasa por la papelera y no se puede recuperar. Revisa la lista antes de confirmar.

### Qué protege

- **Tus datos.** No toca contraseñas, historial, sesiones ni documentos.
- **Apps en uso.** No borra la caché de un navegador, Discord, VS Code o Slack mientras esté abierto, salvo que también lo marques para cerrar.
- **El sistema.** Los procesos de Windows, los controladores y los antivirus más comunes no se ofrecen para cerrar.
- **Otras carpetas.** Solo trabaja en una lista fija de ubicaciones y nunca sigue enlaces hacia otras.

## Preguntas frecuentes

<details>
<summary><b>¿Va a hacer más rápido mi PC?</b></summary>
<br>
Depende. Si te queda poca memoria libre, cerrar apps que no usas puede notarse. Borrar cachés recupera espacio, pero no acelera el equipo por sí solo.
</details>

<details>
<summary><b>¿Puedo perder trabajo sin guardar?</b></summary>
<br>
Las apps con ventana se cierran como si pulsaras la X, así que pueden pedirte que guardes. Las que corren sin ventana se cierran de golpe, y puede cortarse una llamada o una descarga. Guarda lo que tengas abierto antes de limpiar.
</details>

<details>
<summary><b>¿Qué hace "Compactar"?</b></summary>
<br>
Baja un rato el consumo de memoria sin cerrar nada, pero las apps vuelven a pedir esa memoria al usarlas. Por eso viene apagado. Cerrar apps es lo que libera memoria de verdad.
</details>

<details>
<summary><b>¿Limpia el registro de Windows?</b></summary>
<br>
No. Libera muy poco y puede dañar el sistema.
</details>

<details>
<summary><b>¿Necesita permisos de administrador?</b></summary>
<br>
No. Lo que requiera esos permisos se deja como está y se cuenta como omitido.
</details>

<details>
<summary><b>¿Cómo sé que no envía mis datos?</b></summary>
<br>
Soplo no tiene código que use internet, y además le corta la red a WebView2, el componente de Microsoft que dibuja su ventana. En cada cambio, <a href="pruebas/sin-red.ps1">una prueba automática</a> abre el programa en Windows y falla si detecta una sola conexión.
</details>

<details>
<summary><b>¿Cómo lo desinstalo?</b></summary>
<br>
Borra <code>Soplo.exe</code> y la carpeta <code>%LOCALAPPDATA%\Soplo</code>, donde quedan el idioma que elegiste y unos pocos MB que WebView2 usa para mostrar la ventana. No deja nada más.
</details>

## Compilar desde el código

Necesitas [Go](https://go.dev/dl/) 1.26 o más nuevo. Las librerías vienen incluidas, así que no se descarga nada más.

```powershell
git clone https://github.com/Ashdamy/soplo
cd soplo
go test .
go build -trimpath -ldflags "-s -w -H windowsgui" -o Soplo.exe .
```

<details>
<summary><b>Estructura del proyecto</b></summary>
<br>

| Archivo | Qué hace |
|---|---|
| `main.go` | Abre la ventana y conecta la interfaz con el motor |
| `trabajo.go` | Los dos trabajos: escanear y limpiar |
| `disco.go` | La lista fija de carpetas y el borrado |
| `apps_windows.go` | Procesos, ventanas y protecciones |
| `idiomas.go` | Elige el idioma según Windows |
| `ui/index.html` | Toda la interfaz |
| `ui/idiomas/` | Los textos, un archivo por idioma |
| `pruebas/sin-red.ps1` | Comprueba que no se conecte a internet |
| `terceros/` | Librerías incluidas |

La interfaz nunca le manda rutas al motor, solo nombres de categorías, de apps y de idiomas. Cada cambio se compila y se prueba en Windows con GitHub Actions.

</details>

## Participar

¿Encontraste un fallo o tienes una idea? [Abre un issue](../../issues/new) y cuenta qué versión de Windows usas, qué esperabas y qué pasó. Los pull requests también son bienvenidos.

**Traducir Soplo a otro idioma** es una buena forma de empezar y no hace falta programar: copia `ui/idiomas/es.json`, guárdalo con el código de tu idioma (por ejemplo `pt.json`) y traduce los textos, sin cambiar lo que va entre llaves, como `{n}`. Las pruebas avisan si falta algo.

## Créditos

Idea y dirección del proyecto: **[Santiago Restrepo Agudelo](https://github.com/Ashdamy)**. Código e interfaz desarrollados con ayuda de Claude, de Anthropic.

Usa [go-webview2](https://github.com/jchv/go-webview2), [go-winloader](https://github.com/jchv/go-winloader), [golang.org/x/sys](https://github.com/golang/sys) y la tipografía [Barlow](https://github.com/jpt/barlow), cada uno con su propia licencia. La copia de go-webview2 tiene un añadido propio para cortar la red.

## Licencia

[MIT](LICENSE) © 2026 Santiago Restrepo Agudelo
