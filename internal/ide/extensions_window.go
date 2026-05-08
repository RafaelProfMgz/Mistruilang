package ide

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mini-ide/internal/extensions"
	"mini-ide/internal/plugins"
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
	case extensions.TypePlugins:
		return a.newPluginManagerContent(parent)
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

func (a *App) newPluginManagerContent(parent fyne.Window) fyne.CanvasObject {
	catalog := plugins.NewCatalog(a.extensionsHome.Dir(extensions.TypePlugins))
	var options []plugins.Descriptor
	currentIndex := 0

	statusLabel := widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord

	nameLabel := widget.NewLabel("")
	descriptionLabel := widget.NewLabel("")
	descriptionLabel.Wrapping = fyne.TextWrapWord
	versionLabel := widget.NewLabel("")
	authorLabel := widget.NewLabel("")
	tagsLabel := widget.NewLabel("")
	tagsLabel.Wrapping = fyne.TextWrapWord
	pathLabel := widget.NewLabel("")
	pathLabel.Wrapping = fyne.TextWrapWord

	formatButton := widget.NewButtonWithIcon("Formatar arquivo atual", fynetheme.DocumentSaveIcon(), nil)
	formatButton.Disable()

	refreshSelection := func() {
		if len(options) == 0 {
			nameLabel.SetText("Nenhum plugin instalado")
			descriptionLabel.SetText("Instale plugins pela Loja de Extensões.")
			versionLabel.SetText("")
			authorLabel.SetText("")
			tagsLabel.SetText("")
			pathLabel.SetText("")
			formatButton.Disable()
			return
		}
		if currentIndex < 0 || currentIndex >= len(options) {
			currentIndex = 0
		}

		selected := options[currentIndex]
		nameLabel.SetText(selected.Name)
		descriptionLabel.SetText(selected.Description)
		versionLabel.SetText("Versão: " + selected.Version)
		authorLabel.SetText("Autor: " + selected.Author)
		tagsLabel.SetText("Tags: " + strings.Join(selected.Tags, ", "))
		pathLabel.SetText("Local: " + selected.Path)

		if a.session.CurrentFile() != "" {
			if _, ok := plugins.FormatterCommand(selected.ID, a.session.CurrentFile()); ok {
				formatButton.Enable()
				return
			}
		}
		formatButton.Disable()
	}

	reloadOptions := func(showErrors bool) {
		loadedOptions, err := catalog.List()
		options = loadedOptions
		if showErrors && err != nil {
			dialog.ShowError(err, parent)
		} else if err != nil {
			statusLabel.SetText("Alguns plugins não puderam ser carregados: " + err.Error())
		} else {
			statusLabel.SetText("")
		}
		if currentIndex >= len(options) {
			currentIndex = 0
		}
		refreshSelection()
	}

	pluginList := widget.NewList(
		func() int { return len(options) },
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel(""),
			)
		},
		func(id widget.ListItemID, object fyne.CanvasObject) {
			if id >= len(options) {
				return
			}
			box := object.(*fyne.Container)
			box.Objects[0].(*widget.Label).SetText(options[id].Name)
			box.Objects[1].(*widget.Label).SetText(options[id].ID)
		},
	)
	pluginList.OnSelected = func(id widget.ListItemID) {
		currentIndex = id
		refreshSelection()
	}

	formatButton.OnTapped = func() {
		if currentIndex < 0 || currentIndex >= len(options) {
			return
		}
		filePath := a.session.CurrentFile()
		if filePath == "" {
			dialog.ShowInformation("Formatar", "Abra um arquivo antes de formatar.", parent)
			return
		}
		if err := a.session.Save(a.editor.Text); err != nil {
			dialog.ShowError(err, parent)
			return
		}

		selected := options[currentIndex]
		statusLabel.SetText("Formatando com " + selected.Name + "...")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			out, err := plugins.RunFormatter(ctx, selected.ID, filePath)
			fyne.Do(func() {
				if err != nil {
					statusLabel.SetText(fmt.Sprintf("Falha: %v\n%s", err, out))
					return
				}
				data, readErr := os.ReadFile(filePath)
				if readErr != nil {
					statusLabel.SetText("Formatado, mas não foi possível recarregar: " + readErr.Error())
					return
				}
				a.editor.SetText(string(data))
				statusLabel.SetText("Arquivo formatado com " + selected.Name + ".")
			})
		}()
	}

	header := container.NewBorder(
		nil,
		nil,
		widget.NewLabel("Plugins"),
		container.NewHBox(
			widget.NewButtonWithIcon("Abrir pasta", fynetheme.FolderOpenIcon(), func() {
				a.openExtensionsTypeDirectory(extensions.TypePlugins)
			}),
			widget.NewButtonWithIcon("Recarregar", fynetheme.ViewRefreshIcon(), func() {
				reloadOptions(true)
				pluginList.Refresh()
			}),
		),
		nil,
	)

	details := container.NewVBox(
		nameLabel,
		descriptionLabel,
		versionLabel,
		authorLabel,
		tagsLabel,
		pathLabel,
		widget.NewSeparator(),
		formatButton,
		statusLabel,
	)

	reloadOptions(false)
	pluginList.Refresh()
	if len(options) > 0 {
		pluginList.Select(currentIndex)
	}

	return container.NewBorder(
		container.NewVBox(
			header,
			widget.NewLabel("Plugins instalados ficam em ~/.config/mini-ide/extensions/plugins. Formatadores usam o CLI correspondente quando ele existe no PATH."),
			widget.NewSeparator(),
		),
		nil,
		nil,
		nil,
		container.NewHSplit(pluginList, container.NewPadded(details)),
	)
}
