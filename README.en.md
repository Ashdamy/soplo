<p align="center">
  <img src="recursos/compartir.png" alt="Soplo: a friendly disk and RAM cleaner for Windows" width="100%">
</p>

<p align="center">
  <a href="README.md"><img src="https://img.shields.io/badge/Espa%C3%B1ol-555555?style=for-the-badge" alt="Leer en español" height="34"></a>
  <a href="README.en.md"><img src="https://img.shields.io/badge/Read%20in%20English-1a2ea8?style=for-the-badge" alt="Read in English" height="34"></a>
</p>

<p align="center">
  <a href="../../actions/workflows/compilar.yml"><img src="../../actions/workflows/compilar.yml/badge.svg?branch=main" alt="Build status"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%26%2011-1a2ea8" alt="Windows 10 and 11">
  <img src="https://img.shields.io/badge/made%20with-Go-4b63f0" alt="Made with Go">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-efe6d4" alt="MIT license"></a>
</p>

<p align="center">
  <b>A disk and memory cleaner for Windows that makes sense even if computers don't.</b><br>
  Free, open source and fully offline.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download Soplo.exe</b></a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#exactly-what-it-deletes">What it deletes</a> ·
  <a href="#faq">FAQ</a>
</p>

![Soplo scans, shows junk as dust bunnies and removes it after you confirm](recursos/en/demo.gif)

<p align="center"><sub>Demo with sample data.</sub></p>

## Why it exists

Many cleaners show technical lists and a button that doesn't say what is about to happen. Soplo (Spanish for "a puff of air") draws the inside of your PC instead: disk junk becomes **dust bunnies** and memory-hungry apps become **chips**. Tap one, read what it is and what happens if you remove it, then decide.

- **Clear.** Every item is explained in one plain sentence.
- **You stay in charge.** You always see the full list before anything is deleted or closed.
- **Private.** No internet connection, no account, no data sent.
- **Small.** A single file of about 4 MB with nothing to install.
- **In your language.** It opens in English or Spanish depending on your Windows, and you can switch from the window.

## How it works

1. **Scan.** Soplo measures caches, temporary files and running apps. Nothing is touched yet.
2. **Choose.** Safe items come preselected. Dust bunnies that are awake will go, sleeping ones stay.
3. **Blow.** Review the list, confirm, and see how much space and memory you got back.

| Disk | Memory |
|---|---|
| ![Dust bunnies sized by how much each type of file takes up](recursos/en/disco.png) | ![Chips showing the apps that use memory](recursos/en/memoria.png) |

## Download

1. Get `Soplo.exe` from [the latest release](../../releases/latest).
2. Open it and press **Scan my PC**.

You need 64-bit Windows 10 or 11. Soplo uses Microsoft Edge WebView2, which ships with Windows 11. If it is missing, Soplo tells you.

> [!NOTE]
> Soplo isn't code-signed yet, so Windows may show "Windows protected your PC". To open it, click **More info** and then **Run anyway**. If you'd rather not trust the `.exe`, you can [build it yourself](#build-from-source).

## Exactly what it deletes

| Dust bunny | What it covers | Preselected |
|---|---|:---:|
| App leftovers | `%LOCALAPPDATA%\Temp`, only items older than 24 hours | Yes |
| Windows leftovers | `C:\Windows\Temp`, only items older than 24 hours | Yes |
| Browser cache | Chrome, Edge, Brave, Opera and Firefox | Yes |
| App cache | Discord, VS Code and Slack | Yes |
| Photo thumbnails | Explorer's `thumbcache_*.db` | Yes |
| Error reports | `CrashDumps` and `WER` | Yes |
| Game cache | DirectX, NVIDIA and AMD | No |
| npm and pip downloads | `npm-cache\_cacache` and `pip\Cache` | No |
| Recycle Bin | Everything in it | No |

> [!WARNING]
> Files deleted by Soplo skip the Recycle Bin and cannot be recovered. Check the list before you confirm.

### What it protects

- **Your data.** It never touches passwords, history, sessions or documents.
- **Apps in use.** It won't clear the cache of a browser, Discord, VS Code or Slack while it is open, unless you also choose to close it.
- **The system.** Windows processes, drivers and the most common antivirus programs are never offered for closing.
- **Other folders.** It only works in a fixed list of locations and never follows links out of them.

## FAQ

<details>
<summary><b>Will it make my PC faster?</b></summary>
<br>
It depends. If you are low on free memory, closing apps you don't use can make a difference. Clearing caches frees up space but doesn't speed up the PC by itself.
</details>

<details>
<summary><b>Can I lose unsaved work?</b></summary>
<br>
Apps with a window are closed as if you had clicked the X, so they can ask you to save. Apps running without a window are closed abruptly, which can cut off a call or a download. Save your work before you clean.
</details>

<details>
<summary><b>What does "Compact" do?</b></summary>
<br>
It lowers memory use for a while without closing anything, but apps ask for that memory again as you use them. That's why it is off by default. Closing apps is what really frees memory.
</details>

<details>
<summary><b>Does it clean the Windows registry?</b></summary>
<br>
No. It frees very little and can damage the system.
</details>

<details>
<summary><b>Does it need administrator rights?</b></summary>
<br>
No. Anything that needs them is left alone and counted as skipped.
</details>

<details>
<summary><b>How do I know it doesn't send my data?</b></summary>
<br>
Soplo has no code that uses the internet, and it also cuts off network access for WebView2, the Microsoft component that draws its window. On every change, <a href="pruebas/sin-red.ps1">an automated test</a> opens the program on Windows and fails if it detects a single connection.
</details>

<details>
<summary><b>How do I uninstall it?</b></summary>
<br>
Delete <code>Soplo.exe</code> and the <code>%LOCALAPPDATA%\Soplo</code> folder, which holds the language you chose and a few MB WebView2 uses to display the window. Nothing else is left behind.
</details>

## Build from source

You need [Go](https://go.dev/dl/) 1.26 or newer. Libraries are included, so nothing else is downloaded.

```powershell
git clone https://github.com/Ashdamy/soplo
cd soplo
go test .
go build -trimpath -ldflags "-s -w -H windowsgui" -o Soplo.exe .
```

## Contributing

Found a bug or have an idea? [Open an issue](../../issues/new) in English or Spanish and include your Windows version, what you expected and what happened. Pull requests are welcome too.

**Translating Soplo** is a good first contribution and needs no programming: copy `ui/idiomas/en.json`, save it under your language code (for example `fr.json`) and translate the texts, leaving anything in braces such as `{n}` unchanged. The tests tell you if something is missing.

## Credits

Idea and project direction: **[Santiago Restrepo Agudelo](https://github.com/Ashdamy)**. Code and interface developed with help from Claude, by Anthropic.

It uses [go-webview2](https://github.com/jchv/go-webview2), [go-winloader](https://github.com/jchv/go-winloader), [golang.org/x/sys](https://github.com/golang/sys) and the [Barlow](https://github.com/jpt/barlow) typeface, each under its own license. The bundled copy of go-webview2 includes a change of ours that cuts off network access.

## License

[MIT](LICENSE) © 2026 Santiago Restrepo Agudelo
