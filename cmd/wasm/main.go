//go:build js && wasm

// Command wasm exposes the notes package to the browser as window.goNotes.
// Notes are persisted in the browser's localStorage.
package main

import (
	"encoding/json"
	"syscall/js"
	"time"

	"github.com/imsmoothlikebutter/claudeCodeTest/notes"
)

const storageKey = "go-notes"

var store *notes.Store

func persist() {
	js.Global().Get("localStorage").Call("setItem", storageKey, store.JSON())
}

func toJS(v any) any {
	b, _ := json.Marshal(v)
	return js.Global().Get("JSON").Call("parse", string(b))
}

func result(v any, err error) any {
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"ok": toJS(v)}
}

func main() {
	saved := js.Global().Get("localStorage").Call("getItem", storageKey)
	data := ""
	if saved.Type() == js.TypeString {
		data = saved.String()
	}
	store, _ = notes.Load(data)

	api := map[string]any{
		// save(id, title, body) — id 0 creates a new note.
		"save": js.FuncOf(func(_ js.Value, a []js.Value) any {
			n, err := store.Save(int64(a[0].Int()), a[1].String(), a[2].String(), time.Now())
			if err == nil {
				persist()
			}
			return result(n, err)
		}),
		"delete": js.FuncOf(func(_ js.Value, a []js.Value) any {
			err := store.Delete(int64(a[0].Int()))
			if err == nil {
				persist()
			}
			return result(true, err)
		}),
		"search": js.FuncOf(func(_ js.Value, a []js.Value) any {
			return toJS(store.Search(a[0].String()))
		}),
	}
	js.Global().Set("goNotes", js.ValueOf(api))
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("goNotesReady"))
	select {} // keep the Go runtime alive
}
