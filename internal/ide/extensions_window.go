package ide

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mini-ide/internal/extensions"
	ideThemes "mini-ide/internal/themes"
)

func (a *App) openExtensionsManager() {
	manager := a.fyneApp.NewWindow("Extensões")
	typeContent := container.NewMax()

	typeOptions := extensions.SupportedTypes()
	typeLabels := make([]string, 0, len(typeOptions))
	typeLookup := make(map[string]extensions.Type, len(typeOptions))
	for _, option := range typeOptions {
		label := option.Label()
		typeLabels = append(typeLabels, label)
		typeLookup[label] = option
	}

	typeSelector := widget.NewRadioGroup(typeLabels, func(selected string) {
		typeContent.Objects = []fyne.CanvasObject{a.extensionsTypeContent(manager, typeLookup[selected])}
		typeContent.Refresh()
	})
	typeSelector.Required = true

	sidebar := container.NewBorder(
		widget.NewLabel("Tipos"),
		nil,
		nil,
		nil,
		typeSelector,
	)

	layout := container.NewHSplit(sidebar, typeContent)
	layout.Offset = 0.22

	manager.SetContent(layout)
	manager.Resize(fyne.NewSize(900, 560))
	typeSelector.SetSelected(typeOptions[0].Label())
	manager.Show()
}

func (a *App) extensionsTypeContent(parent fyne.Window, extensionType extensions.Type) fyne.CanvasObject {
	switch extensionType {
	case extensions.TypeThemes:
		return a.newThemeManagerContent(parent)
	default:
		return widget.NewLabel("Tipo de extensão ainda não suportado.")
	}
}

func (a *App) newThemeManagerContent(parent fyne.Window) fyne.CanvasObject {
	var options []ideThemes.Descriptor
	currentIndex := 0

	statusLabel := widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord
	currentThemeLabel := widget.NewLabel("")

	nameLabel := widget.NewLabel("")
	descriptionLabel := widget.NewLabel("")
	descriptionLabel.Wrapping = fyne.TextWrapWord
	sourceLabel := widget.NewLabel("")
	pathLabel := widget.NewLabel("")
	pathLabel.Wrapping = fyne.TextWrapWord

	applyButton := widget.NewButton("Aplicar tema", nil)

	refreshSelection := func() {
		if len(options) == 0 {
			currentThemeLabel.SetText("Nenhum tema disponível")
			nameLabel.SetText("Sem temas")
			descriptionLabel.SetText("Adicione um pack em extensions/themes/<nome>/theme.json ou use um tema interno.")
			sourceLabel.SetText("")
			pathLabel.SetText("")
			applyButton.Disable()
			return
		}

		if currentIndex < 0 || currentIndex >= len(options) {
			currentIndex = 0
		}

		selected := options[currentIndex]
		currentThemeLabel.SetText("Tema ativo: " + a.currentThemeID)
		nameLabel.SetText(selected.Name)
		descriptionLabel.SetText(selected.Description)
		sourceLabel.SetText("Origem: " + selected.Source)
		if selected.Path == "" {
			pathLabel.SetText("Local: tema interno")
		} else {
			pathLabel.SetText("Local: " + selected.Path)
		}
		applyButton.Enable()
	}

	reloadOptions := func(showErrors bool) {
		loadedOptions, err := a.themeCatalog.List()
		options = loadedOptions
		if showErrors && err != nil {
			dialog.ShowError(err, parent)
		} else if err != nil {
			statusLabel.SetText("Alguns temas não puderam ser carregados: " + err.Error())
		} else {
			statusLabel.SetText("")
		}

		for index, option := range options {
			if option.ID == a.currentThemeID {
				currentIndex = index
				break
			}
		}
		refreshSelection()
	}

	themeList := widget.NewList(
		func() int {
			return len(options)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.ListItemID, object fyne.CanvasObject) {
			label := object.(*widget.Label)
			if len(options) == 0 {
				label.SetText("")
				return
			}

			title := options[id].Name
			if options[id].ID == a.currentThemeID {
				title += " (ativo)"
			}
			label.SetText(title)
		},
	)
	themeList.OnSelected = func(id widget.ListItemID) {
		currentIndex = id
		refreshSelection()
	}

	applyButton.OnTapped = func() {
		selected := options[currentIndex]
		if err := a.applyThemeByID(selected.ID); err != nil {
			dialog.ShowError(err, parent)
			return
		}

		currentThemeLabel.SetText("Tema ativo: " + selected.Name)
		statusLabel.SetText("Tema aplicado: " + selected.Name)
		themeList.Refresh()
		refreshSelection()
	}

	header := container.NewBorder(
		nil,
		nil,
		widget.NewLabel("Temas"),
		container.NewHBox(
			widget.NewButtonWithIcon("Abrir pasta", fynetheme.FolderOpenIcon(), func() {
				a.openExtensionsTypeDirectory(extensions.TypeThemes)
			}),
			widget.NewButtonWithIcon("Recarregar", fynetheme.ViewRefreshIcon(), func() {
				reloadOptions(true)
				themeList.Refresh()
			}),
		),
		nil,
	)

	details := container.NewVBox(
		currentThemeLabel,
		widget.NewSeparator(),
		nameLabel,
		descriptionLabel,
		sourceLabel,
		pathLabel,
		applyButton,
		statusLabel,
	)

	reloadOptions(false)
	themeList.Refresh()
	if len(options) > 0 {
		themeList.Select(currentIndex)
	}

	return container.NewBorder(
		container.NewVBox(
			header,
			widget.NewLabel("Selecione temas por tipo de extensão. Os temas instalados pelo usuário ficam em ~/.config/mini-ide/extensions/themes."),
			widget.NewSeparator(),
		),
		nil,
		nil,
		nil,
		container.NewHSplit(themeList, container.NewPadded(details)),
	)
}
