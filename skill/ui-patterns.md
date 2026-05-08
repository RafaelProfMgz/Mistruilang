# UI Patterns

Padrões recorrentes na camada de UI (Fyne v2) do Mini IDE.

## Sidebar colapsável

Técnica: envolver o painel em `container.NewMax()` e limpar `.Objects` para colapsar.
O `container.Split.Offset = 0.0` sozinho não é suficiente se o conteúdo tiver MinSize > 0.

```go
sidebarContainer := container.NewMax(explorerPanel) // Leading do Split
mainSplit := container.NewHSplit(sidebarContainer, mainPanel)

func toggle() {
    if visible {
        sidebarContainer.Objects = []fyne.CanvasObject{explorerPanel}
        mainSplit.Offset = 0.26
    } else {
        sidebarContainer.Objects = nil
        mainSplit.Offset = 0.0
    }
    sidebarContainer.Refresh()
    mainSplit.Refresh()
}
```

## Atalhos de teclado (VS Code-style)

```go
import "fyne.io/fyne/v2/driver/desktop"

canvas.AddShortcut(
    &desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierControl},
    func(fyne.Shortcut) { saveFile() },
)
// Ctrl+Shift: OR the modifiers
&desktop.CustomShortcut{KeyName: fyne.KeyO, Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift}
```

## Forçar re-renderização após mudança de tema

`fyneApp.Settings().SetTheme(t)` propaga o tema, mas widgets já renderizados
podem não atualizar sem um refresh explícito:

```go
if content := window.Content(); content != nil {
    content.Refresh()
}
```

## Preservar campos existentes em settings ao salvar

Ao atualizar apenas um campo (ex: ThemeID), carregar o Data existente primeiro
para não sobrescrever outros campos (ex: WorkspaceRoot):

```go
existing, _ := settingsStore.Load()
existing.ThemeID = newID
_ = settingsStore.Save(existing)
```

## Split editor

```go
editorSplitWrap := container.NewMax(primaryEditor) // wraps primary or primary+secondary

func toggleSplit() {
    if split {
        hsplit := container.NewHSplit(primary, secondary)
        hsplit.Offset = 0.5
        editorSplitWrap.Objects = []fyne.CanvasObject{hsplit}
    } else {
        editorSplitWrap.Objects = []fyne.CanvasObject{primary}
    }
    editorSplitWrap.Refresh()
}
```

## Activity bar (left, VS Code style)

```go
// Vertical strip of icon-only buttons; top group for views, bottom for settings.
activityBar := container.NewBorder(
    container.NewVBox(explorerBtn, extensionsBtn), // top
    settingsBtn,                                    // bottom
    nil, nil, nil,
)
// Place in the main Border as the left element:
content := container.NewBorder(nil, nil, activityBar, nil, mainSplit)
```

Active state for the currently visible panel:
```go
explorerBtn.Importance = widget.HighImportance  // active
explorerBtn.Importance = widget.MediumImportance // inactive
explorerBtn.Refresh()
```

