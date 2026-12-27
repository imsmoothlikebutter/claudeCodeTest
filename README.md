# Go Notes

A simple note-taking app written in Go, compiled to WebAssembly, and hosted on GitHub Pages.
Notes are stored in your browser's `localStorage`, so they stay on your device and there's no server.

**Live app: https://imsmoothlikebutter.github.io/claudeCodeTest/**

## Features
- Create, edit, and delete notes
- Search by title or body
- Notes persist across page reloads
- Light/dark theme toggle (defaults to your system setting, remembers your choice)

## Layout
| Path | What |
|---|---|
| `notes/` | Core note logic in pure Go (with tests) |
| `cmd/wasm/` | WebAssembly entry point; exposes the logic to the page as `window.goNotes` |
| `web/` | HTML/CSS and a small JS UI layer |
| `build.sh` | Builds the static site into `dist/` |
| `.github/workflows/pages.yml` | Tests, builds, and deploys to GitHub Pages on every push to `main` |

## Run locally
```sh
go test ./...
./build.sh
python3 -m http.server -d dist 8080   # then open http://localhost:8080
```

## Host on GitHub Pages
1. In the repo on GitHub, open **Settings → Pages** and set **Source** to **GitHub Actions**.
2. Push to `main`, or run the "Deploy to GitHub Pages" workflow by hand from the **Actions** tab.
3. The site goes live at `https://<user>.github.io/<repo>/`. For this repo that's https://imsmoothlikebutter.github.io/claudeCodeTest/.
