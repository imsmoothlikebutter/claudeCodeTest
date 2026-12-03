// Thin UI layer; all note logic lives in Go (cmd/wasm, notes/).
const $ = (id) => document.getElementById(id);
let editingId = 0;

// Theme toggle: starts from the saved choice, else the system setting.
const darkQuery = matchMedia("(prefers-color-scheme: dark)");
const currentTheme = () => document.documentElement.dataset.theme || (darkQuery.matches ? "dark" : "light");
function updateThemeButton() {
  const dark = currentTheme() === "dark";
  $("theme").textContent = dark ? "☀️ Light" : "🌙 Dark";
  $("theme").title = dark ? "Switch to light mode" : "Switch to dark mode";
}
$("theme").onclick = () => {
  const next = currentTheme() === "dark" ? "light" : "dark";
  document.documentElement.dataset.theme = next;
  try { localStorage.setItem("go-notes-theme", next); } catch (e) {}
  updateThemeButton();
};
darkQuery.addEventListener("change", updateThemeButton);
updateThemeButton();

function render() {
  const list = $("list");
  list.replaceChildren();
  const found = goNotes.search($("search").value);
  if (found.length === 0) {
    const li = document.createElement("li");
    li.className = "empty";
    li.textContent = $("search").value ? "No matching notes." : "No notes yet.";
    list.append(li);
  }
  for (const n of found) {
    const li = document.createElement("li");
    const h = document.createElement("h2");
    h.textContent = n.title;
    const p = document.createElement("p");
    p.textContent = n.body;
    const meta = document.createElement("div");
    meta.className = "row";
    const time = document.createElement("small");
    time.textContent = new Date(n.updated).toLocaleString();
    const edit = document.createElement("button");
    edit.className = "secondary";
    edit.textContent = "Edit";
    edit.onclick = () => startEdit(n);
    const del = document.createElement("button");
    del.className = "danger";
    del.textContent = "Delete";
    del.onclick = () => {
      if (confirm(`Delete "${n.title}"?`)) {
        goNotes.delete(n.id);
        if (editingId === n.id) resetEditor();
        render();
      }
    };
    meta.append(time, edit, del);
    li.append(h, p, meta);
    list.append(li);
  }
}

function startEdit(n) {
  editingId = n.id;
  $("title").value = n.title;
  $("body").value = n.body;
  $("save").textContent = "Update";
  $("cancel").hidden = false;
  $("title").focus();
}

function resetEditor() {
  editingId = 0;
  $("title").value = "";
  $("body").value = "";
  $("save").textContent = "Save";
  $("cancel").hidden = true;
  $("error").textContent = "";
}

window.addEventListener("goNotesReady", () => {
  $("status").textContent = "Saved in this browser";
  $("save").disabled = false;
  $("save").onclick = () => {
    const r = goNotes.save(editingId, $("title").value, $("body").value);
    if (r.error) { $("error").textContent = r.error; return; }
    resetEditor();
    render();
  };
  $("cancel").onclick = resetEditor;
  $("search").oninput = render;
  render();
});

const go = new Go();
WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject)
  .then((r) => go.run(r.instance))
  .catch((e) => { $("status").textContent = "Failed to load: " + e; });
