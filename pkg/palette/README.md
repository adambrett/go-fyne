# Command palette

Find actions across nested menus, navigate with the arrow keys and run a command with Enter. Escape dismisses the palette and returns focus.

![Example of Command palette](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/palette`.

```go
palette.Show(window.Canvas(), window.MainMenu())
```

Pass a Fyne main menu, including menus built with the command package. The palette skips disabled items and separators. Each query word must occur somewhere in the menu path. Connect the call to a button or a menu shortcut.

## Try it

Run `make run-palette` from the repository root. [View the example](../../examples/palette/main.go).
