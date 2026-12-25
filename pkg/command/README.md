# Menu commands and shortcut help

Define a menu label, keyboard shortcut, action and availability check together. Build the menu and its shortcut reference from the same definitions.

![Example of Menu commands and shortcut help](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/command`.

```go
save := command.Command{
    Label: "Save", Key: fyne.KeyS, Run: saveDocument, Enabled: isDirty,
}
file := fyne.NewMenu("File", save.Item())
help := command.Help(save)
```

The shortcut uses Command on macOS and Ctrl elsewhere. Set `Extra` for modifiers such as Shift. Rebuild menu items and help after availability changes. `Invoke` also checks availability when a shortcut fires.

## Try it

Run `make run-command` from the repository root. [View the example](../../examples/command/main.go).
