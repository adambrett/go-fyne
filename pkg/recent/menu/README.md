# Open Recent menu

Show recent files in a File menu, reopen an item, or clear the history without deleting files. Identical names include their paths.

![Example of Open Recent menu](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/recent/menu`.

```go
history := recent.New(app.Preferences())
items := menu.New(history, openDocument)
window.SetMainMenu(fyne.NewMainMenu(fyne.NewMenu("File", items.Item)))
```

`openDocument` receives a `recent.Item`. Call `items.Refresh()` after changing the store, then refresh the parent File menu. `OnChanged` lets the host rebuild the native menu after Clear, once the click has finished.

## Try it

Run `make run-recentmenu` from the repository root. [View the example](../../../examples/recentmenu/main.go).
