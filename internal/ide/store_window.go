package ide

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mini-ide/internal/store"
)

// openStoreWindow opens the extension store where users can browse and install
// themes (and future extension types) with a single click.
func (a *App) openStoreWindow() {
	storeWin := a.fyneApp.NewWindow("Loja de Extensões")
	storeWin.Resize(fyne.NewSize(960, 620))

	catalog := store.NewLocalCatalog()
	installer := store.NewInstaller(a.extensionsHome.Root())

	// ── state ──────────────────────────────────────────────────────────────
	var currentType store.Type = store.TypeTheme
	var items []store.Item
	selectedIdx := -1

	// ── widgets ────────────────────────────────────────────────────────────
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("🔍  Buscar extensões…")

	typeRadio := widget.NewRadioGroup([]string{"🎨  Temas", "🧩  Plugins"}, nil)
	typeRadio.SetSelected("🎨  Temas")

	// list on the left
	itemList := widget.NewList(
		func() int { return len(items) },
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel(""),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id >= len(items) {
				return
			}
			it := items[id]
			vb := obj.(*fyne.Container)
			vb.Objects[0].(*widget.Label).SetText(it.Name)
			vb.Objects[1].(*widget.Label).SetText(it.Description)
		},
	)

	// detail panel on the right
	detailName := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true, Italic: false})
	detailAuthor := widget.NewLabel("")
	detailVersion := widget.NewLabel("")
	detailDesc := widget.NewLabel("")
	detailDesc.Wrapping = fyne.TextWrapWord
	statusLabel := widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord

	installBtn := widget.NewButtonWithIcon("Instalar", fynetheme.DownloadIcon(), nil)
	installBtn.Disable()

	updateDetail := func() {
		if selectedIdx < 0 || selectedIdx >= len(items) {
			detailName.SetText("Selecione uma extensão")
			detailAuthor.SetText("")
			detailVersion.SetText("")
			detailDesc.SetText("")
			statusLabel.SetText("")
			installBtn.Disable()
			return
		}
		it := items[selectedIdx]
		detailName.SetText(it.Name)
		detailAuthor.SetText("Autor: " + it.Author)
		detailVersion.SetText("Versão: " + it.Version)
		detailDesc.SetText(it.Description)

		if installer.IsInstalled(it) {
			statusLabel.SetText("✅  Já instalado")
			installBtn.SetText("Reinstalar")
		} else {
			statusLabel.SetText("")
			installBtn.SetText("Instalar")
		}
		installBtn.Enable()
	}

	installBtn.OnTapped = func() {
		if selectedIdx < 0 || selectedIdx >= len(items) {
			return
		}
		it := items[selectedIdx]
		installBtn.Disable()
		statusLabel.SetText("⏳  Instalando…")

		go func() {
			err := installer.Install(context.Background(), it)
			fyne.Do(func() {
				if err != nil {
					statusLabel.SetText("❌  Erro: " + err.Error())
					dialog.ShowError(err, storeWin)
				} else {
					statusLabel.SetText("✅  Instalado! Abra 'Extensões' para aplicar.")
					installBtn.SetText("Reinstalar")
				}
				installBtn.Enable()
			})
		}()
	}

	itemList.OnSelected = func(id widget.ListItemID) {
		selectedIdx = id
		updateDetail()
	}

	loadItems := func() {
		ctx := context.Background()
		q := searchEntry.Text
		var err error
		if q != "" {
			items, err = catalog.Search(ctx, q)
		} else {
			items, err = catalog.List(ctx, currentType)
		}
		if err != nil {
			dialog.ShowError(err, storeWin)
			return
		}
		selectedIdx = -1
		itemList.Refresh()
		updateDetail()
	}

	typeRadio.OnChanged = func(label string) {
		if label == "🎨  Temas" {
			currentType = store.TypeTheme
		} else {
			currentType = store.TypePlugin
		}
		loadItems()
	}
	searchEntry.OnChanged = func(_ string) { loadItems() }

	loadItems() // initial load

	// ── layout ─────────────────────────────────────────────────────────────
	sidebar := container.NewBorder(
		widget.NewLabelWithStyle("Categorias", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, nil, nil,
		typeRadio,
	)

	listPanel := container.NewBorder(searchEntry, nil, nil, nil, itemList)

	detailScroll := container.NewScroll(container.NewVBox(
		detailName,
		detailAuthor,
		detailVersion,
		widget.NewSeparator(),
		detailDesc,
		widget.NewSeparator(),
		statusLabel,
		installBtn,
	))

	centerSplit := container.NewHSplit(listPanel, detailScroll)
	centerSplit.Offset = 0.5

	mainSplit := container.NewHSplit(sidebar, centerSplit)
	mainSplit.Offset = 0.18

	storeWin.SetContent(container.NewPadded(mainSplit))
	storeWin.Show()
}
