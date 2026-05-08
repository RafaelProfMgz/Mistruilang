package ide

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	fyneterm "github.com/fyne-io/terminal"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mini-ide/internal/ai"
	"mini-ide/internal/extensions"
	"mini-ide/internal/git"
	"mini-ide/internal/runner"
	"mini-ide/internal/settings"
	"mini-ide/internal/syntax"
	ideThemes "mini-ide/internal/themes"
	"mini-ide/internal/workspace"
)

const (
	baseTitle     = "Mini IDE"
	initialText   = "Abra um arquivo para editar..."
	outputText    = "Console output"
	explorerTitle = "EXPLORER"
)

type App struct {
	fyneApp        fyne.App
	window         fyne.Window
	editor         *widget.Entry
	syntaxPreview  *widget.TextGrid
	output         *widget.Entry
	editorHeader   *widget.Label
	workspaceLabel *widget.Label
	fileTree       *widget.Tree
	bottomTabBar   *fyne.Container
	bottomContent  *fyne.Container
	bottomTabItems []*bottomTabItem
	selectedBottom int
	termInstances  []*fyneterm.Terminal
	terminalSeq    int

	// sidebar toggle state
	sidebarContainer *fyne.Container
	mainSplit        *container.Split
	explorerPanel    fyne.CanvasObject
	explorerBtn      *widget.Button // activity bar — highlights when sidebar is open
	gitBtn           *widget.Button // activity bar — git panel toggle
	sidebarVisible   bool
	currentView      string            // "explorer" | "git"
	gitStatusCache   map[string]string // abs-path → badge (M/U/A/D)

	// split editor state
	secondaryEditor *widget.Entry
	editorSplitWrap *fyne.Container
	splitEnabled    bool

	session        *workspace.Session
	fileTreeModel  *workspace.FileTree
	extensionsHome *extensions.Home
	settingsStore  *settings.Store
	themeCatalog   *ideThemes.Catalog
	currentThemeID string
	syntaxTokens   []syntax.Token
	syntaxStyles   map[string]widget.TextGridStyle
	runner         *runner.GoRunner
	startupErr     error
}

type bottomTabItem struct {
	title     string
	content   fyne.CanvasObject
	terminal  *fyneterm.Terminal
	closeable bool
}

func Run() {
	newApp().run()
}

func newApp() *App {
	fyneInstance := fyneapp.NewWithID("com.mini-ide.app")
	window := fyneInstance.NewWindow(baseTitle)

	// Load settings early to restore last workspace.
	settingsStore := defaultSettingsStore()
	savedSettings, _ := settingsStore.Load()

	workspaceRoot := savedSettings.WorkspaceRoot
	if workspaceRoot == "" {
		workspaceRoot = workingDirectory()
	}

	extensionsHome, startupErr := defaultExtensionsHome(workspaceRoot)

	editor := widget.NewMultiLineEntry()
	editor.SetPlaceHolder(initialText)
	editor.TextStyle = fyne.TextStyle{Monospace: true}

	syntaxPreview := widget.NewTextGrid()

	secondaryEditor := widget.NewMultiLineEntry()
	secondaryEditor.SetPlaceHolder("Split editor...")
	secondaryEditor.TextStyle = fyne.TextStyle{Monospace: true}

	output := widget.NewMultiLineEntry()
	output.SetPlaceHolder(outputText)
	output.Disable()

	app := &App{
		fyneApp:         fyneInstance,
		window:          window,
		editor:          editor,
		syntaxPreview:   syntaxPreview,
		secondaryEditor: secondaryEditor,
		output:          output,
		editorHeader:    widget.NewLabel("Sem arquivo aberto"),
		workspaceLabel:  widget.NewLabel(workspaceRoot),
		session:         workspace.NewSession(baseTitle, workspaceRoot),
		fileTreeModel:   workspace.NewFileTree(workspaceRoot),
		extensionsHome:  extensionsHome,
		settingsStore:   settingsStore,
		themeCatalog:    ideThemes.NewCatalog(extensionsHome),
		currentThemeID:  ideThemes.BuiltinSystemID,
		runner:          runner.NewGoRunner(20 * time.Second),
		startupErr:      startupErr,
		sidebarVisible:  true,
		currentView:     "explorer",
		gitStatusCache:  make(map[string]string),
	}

	if savedSettings.ThemeID != "" {
		app.currentThemeID = savedSettings.ThemeID
	}
	app.bootstrapTheme()
	app.editor.OnChanged = func(_ string) {
		app.updateSyntaxHighlight(true)
	}
	app.fileTree = app.newExplorerTree()

	return app
}

func (a *App) run() {
	// ── Activity bar (left vertical strip, VS Code style) ──────────────────
	a.explorerBtn = widget.NewButtonWithIcon("", fynetheme.FolderOpenIcon(), func() {
		if a.sidebarVisible && a.currentView == "explorer" {
			a.hideSidebar()
		} else {
			a.showSidebarView("explorer")
		}
	})
	a.explorerBtn.Importance = widget.HighImportance // sidebar starts open

	a.gitBtn = widget.NewButtonWithIcon("", fynetheme.HistoryIcon(), func() {
		if a.sidebarVisible && a.currentView == "git" {
			a.hideSidebar()
		} else {
			a.showSidebarView("git")
		}
	})

	extensionsBtn := widget.NewButtonWithIcon("", fynetheme.StorageIcon(), a.openExtensionsManager)
	settingsBtn := widget.NewButtonWithIcon("", fynetheme.SettingsIcon(), a.showSettings)

	activityBar := container.NewBorder(
		container.NewVBox(a.explorerBtn, a.gitBtn, extensionsBtn),
		settingsBtn,
		nil, nil, nil,
	)

	// ── Explorer sidebar ───────────────────────────────────────────────────
	explorerHeader := container.NewBorder(
		nil, nil,
		widget.NewLabel(explorerTitle),
		widget.NewButtonWithIcon("", fynetheme.FolderOpenIcon(), a.openWorkspace),
		nil,
	)
	a.explorerPanel = container.NewBorder(
		container.NewVBox(explorerHeader, a.workspaceLabel, widget.NewSeparator()),
		nil, nil, nil,
		container.NewScroll(a.fileTree),
	)
	a.sidebarContainer = container.NewMax(a.explorerPanel)

	// ── Editor area (header with inline actions + split-aware content) ─────
	a.editorSplitWrap = container.NewMax(a.primaryEditorContent())

	editorActions := container.NewHBox(
		widget.NewButtonWithIcon("", fynetheme.DocumentCreateIcon(), a.newFile),
		widget.NewButtonWithIcon("", fynetheme.DocumentSaveIcon(), a.saveFile),
		widget.NewButtonWithIcon("", fynetheme.MediaPlayIcon(), a.runFile),
		widget.NewSeparator(),
		widget.NewButtonWithIcon("", fynetheme.ViewRestoreIcon(), a.toggleSplit),
	)
	editorHeaderRow := container.NewBorder(nil, nil, a.editorHeader, editorActions, nil)
	editorArea := container.NewBorder(
		container.NewVBox(editorHeaderRow, widget.NewSeparator()),
		nil, nil, nil,
		a.editorSplitWrap,
	)

	// ── Bottom panel: terminal tabs + small "+" button ─────────────────────
	problemsLabel := widget.NewLabel("Nenhum problema encontrado.")
	problemsLabel.Alignment = fyne.TextAlignCenter

	a.bottomTabBar = container.NewHBox()
	a.bottomContent = container.NewMax()
	a.addBottomTab("Console", container.NewScroll(a.output), nil, false)
	a.addBottomTab("Problemas", container.NewCenter(problemsLabel), nil, false)
	bottomPanel := container.NewBorder(container.NewHScroll(a.bottomTabBar), nil, nil, nil, a.bottomContent)

	// Open first terminal automatically (like Zed/VS Code).
	a.addTerminal()

	// ── Main layout ────────────────────────────────────────────────────────
	mainPanel := container.NewVSplit(editorArea, bottomPanel)
	mainPanel.Offset = 0.72

	a.mainSplit = container.NewHSplit(a.sidebarContainer, mainPanel)
	a.mainSplit.Offset = 0.26

	// activityBar left | mainSplit centre (no top bar, no status bar)
	content := container.NewBorder(nil, nil, activityBar, nil, a.mainSplit)

	a.refreshExplorer()
	a.loadGitStatus()
	a.window.SetContent(content)
	a.registerShortcuts()
	a.window.Resize(fyne.NewSize(1280, 820))
	if a.startupErr != nil {
		dialog.ShowError(a.startupErr, a.window)
	}
	a.window.ShowAndRun()
}

// hideSidebar collapses the sidebar panel without changing currentView.
func (a *App) hideSidebar() {
	a.sidebarContainer.Objects = nil
	a.mainSplit.Offset = 0.0
	a.sidebarVisible = false
	a.updateActivityBar()
	a.sidebarContainer.Refresh()
	a.mainSplit.Refresh()
}

// showSidebarView switches the sidebar to the named view and opens it.
// Supported values: "explorer", "git".
func (a *App) showSidebarView(view string) {
	var content fyne.CanvasObject
	switch view {
	case "git":
		if a.session.WorkspaceRoot() == "" {
			dialog.ShowInformation("Git", "Nenhum workspace aberto.", a.window)
			return
		}
		repo, err := git.Open(a.session.WorkspaceRoot())
		if err != nil {
			content = a.buildNoGitPanel()
		} else {
			content = a.buildGitPanel(repo)
		}
	default:
		view = "explorer"
		content = a.explorerPanel
	}
	a.currentView = view
	a.sidebarContainer.Objects = []fyne.CanvasObject{content}
	a.mainSplit.Offset = 0.26
	a.sidebarVisible = true
	a.updateActivityBar()
	a.sidebarContainer.Refresh()
	a.mainSplit.Refresh()
}

// toggleSidebar toggles sidebar visibility, always restoring the explorer (Ctrl+B).
func (a *App) toggleSidebar() {
	if a.sidebarVisible {
		a.hideSidebar()
	} else {
		a.showSidebarView("explorer")
	}
}

// updateActivityBar syncs activity-bar button highlights with the active view.
func (a *App) updateActivityBar() {
	explorerActive := a.sidebarVisible && a.currentView == "explorer"
	gitActive := a.sidebarVisible && a.currentView == "git"

	if explorerActive {
		a.explorerBtn.Importance = widget.HighImportance
	} else {
		a.explorerBtn.Importance = widget.MediumImportance
	}
	if a.gitBtn != nil {
		if gitActive {
			a.gitBtn.Importance = widget.HighImportance
		} else {
			a.gitBtn.Importance = widget.MediumImportance
		}
		a.gitBtn.Refresh()
	}
	a.explorerBtn.Refresh()
}

// loadGitStatus refreshes git status badges for the file tree asynchronously.
// Safe to call from any goroutine; UI updates are dispatched via fyne.Do.
func (a *App) loadGitStatus() {
	root := a.session.WorkspaceRoot()
	if root == "" {
		return
	}
	go func() {
		repo, err := git.Open(root)
		if err != nil {
			return // not a git repo — leave existing badges as-is
		}
		statuses, err := repo.Status()
		if err != nil {
			return
		}
		cache := make(map[string]string, len(statuses))
		for _, s := range statuses {
			cache[s.Path] = s.Label()
		}
		fyne.Do(func() {
			a.gitStatusCache = cache
			a.fileTree.Refresh()
		})
	}()
}

// toggleSplit splits or unsplits the editor pane horizontally.
func (a *App) toggleSplit() {
	a.splitEnabled = !a.splitEnabled
	if a.splitEnabled {
		split := container.NewHSplit(a.primaryEditorContent(), a.secondaryEditor)
		split.Offset = 0.5
		a.editorSplitWrap.Objects = []fyne.CanvasObject{split}
	} else {
		a.editorSplitWrap.Objects = []fyne.CanvasObject{a.primaryEditorContent()}
	}
	a.editorSplitWrap.Refresh()
}

// registerShortcuts registers VS Code-style keyboard shortcuts.
func (a *App) registerShortcuts() {
	add := func(key fyne.KeyName, mod fyne.KeyModifier, fn func()) {
		a.window.Canvas().AddShortcut(
			&desktop.CustomShortcut{KeyName: key, Modifier: mod},
			func(fyne.Shortcut) { fn() },
		)
	}
	add(fyne.KeyN, fyne.KeyModifierControl, a.newFile)
	add(fyne.KeyS, fyne.KeyModifierControl, a.saveFile)
	add(fyne.KeyR, fyne.KeyModifierControl, a.runFile)
	add(fyne.KeyB, fyne.KeyModifierControl, a.toggleSidebar)
	add(fyne.KeyO, fyne.KeyModifierControl, a.openFile)
	add(fyne.KeyO, fyne.KeyModifierControl|fyne.KeyModifierShift, a.openWorkspace)
	add(fyne.KeyT, fyne.KeyModifierControl|fyne.KeyModifierShift, a.addTerminal)
}

func (a *App) newFile() {
	a.session.Reset()
	a.editor.SetText("")
	a.updateWindowTitle()
	a.updateEditorHeader()
	a.updateSyntaxHighlight(true)
	a.fileTree.UnselectAll()
}

func (a *App) openFile() {
	dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if reader == nil {
			return
		}

		path := reader.URI().Path()
		data, readErr := readAllAndClose(reader)
		if readErr != nil {
			dialog.ShowError(readErr, a.window)
			return
		}

		a.openFilePath(path, data)
	}, a.window)
}

func (a *App) saveFile() {
	if a.session.CurrentFile() == "" {
		a.saveFileAs()
		return
	}

	if err := a.session.Save(a.editor.Text); err != nil {
		dialog.ShowError(err, a.window)
		return
	}

	a.updateWindowTitle()
}

func (a *App) saveFileAs() {
	dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if writer == nil {
			return
		}

		path := writer.URI().Path()
		if writeErr := writeAllAndClose(writer, []byte(a.editor.Text)); writeErr != nil {
			dialog.ShowError(writeErr, a.window)
			return
		}

		a.ensureWorkspaceContains(path)
		a.session.Open(path)
		a.updateWindowTitle()
		a.updateEditorHeader()
		a.refreshExplorer()
		a.revealCurrentFile()
	}, a.window)
}

func (a *App) runFile() {
	if a.session.CurrentFile() == "" {
		a.saveFile()
		if a.session.CurrentFile() == "" {
			dialog.ShowInformation("Salvar necessário", "Arquivo precisa ser salvo para executar.", a.window)
			return
		}
	} else if err := a.session.Save(a.editor.Text); err != nil {
		dialog.ShowError(err, a.window)
		return
	}

	a.output.SetText("Executando...")

	go func(filePath string) {
		result := a.runner.Run(context.Background(), filePath)
		fyne.Do(func() {
			a.output.SetText(result)
		})
	}(a.session.CurrentFile())
}

func (a *App) showSettings() {
	win := a.fyneApp.NewWindow("Configurações")

	content := container.NewVBox(
		widget.NewLabel("Workspace: "+a.session.WorkspaceRoot()),
		widget.NewLabel("Extensões: "+a.extensionsHome.Root()),
		widget.NewLabel("Tema ativo: "+a.currentThemeID),
		widget.NewSeparator(),
		widget.NewButton("Gerenciar Extensões / Temas", func() {
			win.Hide()
			a.openExtensionsManager()
		}),
		widget.NewButton("Loja de Extensões", func() {
			win.Hide()
			a.openStoreWindow()
		}),
		widget.NewButton("Configurar IA", func() {
			win.Hide()
			a.openAISettingsWindow()
		}),
	)

	win.SetContent(container.NewPadded(content))
	win.Resize(fyne.NewSize(480, 260))
	win.Show()
}

func (a *App) openAISettingsWindow() {
	win := a.fyneApp.NewWindow("Configurar IA")
	win.Resize(fyne.NewSize(720, 560))

	stored, _ := a.settingsStore.Load()
	current := ai.Normalize(stored.AI)

	enabled := widget.NewCheck("Ativar recursos de IA", nil)
	enabled.SetChecked(current.Enabled)

	status := widget.NewLabel("")
	status.Wrapping = fyne.TextWrapWord

	presetHelp := widget.NewLabel("")
	presetHelp.Wrapping = fyne.TextWrapWord

	modelEntry := widget.NewEntry()
	modelEntry.SetPlaceHolder("Modelo")
	modelEntry.SetText(current.Model)

	baseURLEntry := widget.NewEntry()
	baseURLEntry.SetPlaceHolder("URL base")
	baseURLEntry.SetText(current.BaseURL)

	apiKeyEntry := widget.NewPasswordEntry()
	apiKeyEntry.SetPlaceHolder("API key")
	apiKeyEntry.SetText(current.APIKey)

	commandEntry := widget.NewEntry()
	commandEntry.SetPlaceHolder("Comando do agente externo")
	commandEntry.SetText(current.Command)

	presetNames := ai.PresetNames()
	presetSelect := widget.NewSelect(presetNames, nil)
	if preset, ok := ai.PresetByProvider(current.Provider); ok {
		presetSelect.SetSelected(preset.Name)
		presetHelp.SetText(preset.Description)
	} else if len(presetNames) > 0 {
		presetSelect.SetSelected(presetNames[0])
	}

	readSettings := func() ai.Settings {
		provider := current.Provider
		if preset, ok := ai.PresetByName(presetSelect.Selected); ok {
			provider = preset.Provider
		}
		return ai.Settings{
			Enabled:  enabled.Checked,
			Provider: provider,
			Model:    modelEntry.Text,
			BaseURL:  baseURLEntry.Text,
			APIKey:   apiKeyEntry.Text,
			Command:  commandEntry.Text,
		}
	}

	applyPreset := func(name string) {
		preset, ok := ai.PresetByName(name)
		if !ok {
			return
		}
		current.Provider = preset.Provider
		modelEntry.SetText(preset.Model)
		baseURLEntry.SetText(preset.BaseURL)
		commandEntry.SetText(preset.Command)
		presetHelp.SetText(preset.Description)
		status.SetText("")
	}
	presetSelect.OnChanged = applyPreset

	save := func() error {
		existing, _ := a.settingsStore.Load()
		existing.AI = ai.Normalize(readSettings())
		return a.settingsStore.Save(existing)
	}

	saveBtn := widget.NewButtonWithIcon("Salvar", fynetheme.DocumentSaveIcon(), func() {
		if err := save(); err != nil {
			dialog.ShowError(err, win)
			return
		}
		status.SetText("Configuração de IA salva.")
	})

	testBtn := widget.NewButtonWithIcon("Testar conexão", fynetheme.ConfirmIcon(), func() {
		status.SetText("Testando conexão...")
		settings := ai.Normalize(readSettings())
		go func() {
			err := ai.Check(context.Background(), settings)
			fyne.Do(func() {
				if err != nil {
					status.SetText("Falha: " + err.Error())
					return
				}
				status.SetText("Conexão OK.")
			})
		}()
	})

	openAgentBtn := widget.NewButtonWithIcon("Abrir agente CLI", fynetheme.MediaPlayIcon(), func() {
		settings := ai.Normalize(readSettings())
		if settings.Provider != ai.ProviderExternalCLI {
			dialog.ShowInformation("IA", "Selecione 'Agente CLI externo' para abrir um agente no terminal.", win)
			return
		}
		if err := save(); err != nil {
			dialog.ShowError(err, win)
			return
		}
		a.addCommandTerminal("ai", settings.Command)
	})

	form := widget.NewForm(
		widget.NewFormItem("Preset", presetSelect),
		widget.NewFormItem("Modelo", modelEntry),
		widget.NewFormItem("URL base", baseURLEntry),
		widget.NewFormItem("API key", apiKeyEntry),
		widget.NewFormItem("CLI", commandEntry),
	)

	content := container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("IA", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewLabel("Configure Claude, modelos locais ou endpoints OpenAI-compatible em poucos campos."),
			widget.NewSeparator(),
		),
		container.NewVBox(
			widget.NewSeparator(),
			container.NewHBox(saveBtn, testBtn, openAgentBtn),
			status,
		),
		nil, nil,
		container.NewPadded(container.NewVBox(enabled, presetHelp, form)),
	)

	win.SetContent(content)
	win.Show()
}

func (a *App) openWorkspace() {
	dialog.ShowFolderOpen(func(folder fyne.ListableURI, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if folder == nil {
			return
		}

		root := folder.Path()
		a.session.SetWorkspaceRoot(root)
		a.fileTreeModel.SetRoot(root)
		a.refreshExplorer()
		a.updateWindowTitle()
		a.updateEditorHeader()
		a.saveWorkspaceRoot(root)
		a.loadGitStatus()
	}, a.window)
}

// saveWorkspaceRoot persists the opened workspace so it restores on next launch.
func (a *App) saveWorkspaceRoot(root string) {
	existing, _ := a.settingsStore.Load()
	existing.WorkspaceRoot = root
	_ = a.settingsStore.Save(existing)
}

func (a *App) addTerminal() {
	a.addCommandTerminal("terminal", "")
}

func (a *App) addLazyGitTerminal() {
	a.addCommandTerminal("lazygit", "lazygit")
}

func (a *App) addLazyDockerTerminal() {
	a.addCommandTerminal("lazydocker", "lazydocker")
}

func (a *App) addCommandTerminal(labelPrefix, command string) {
	workdir := a.session.WorkspaceRoot()
	if workdir == "" {
		workdir, _ = os.Getwd()
	}

	if command != "" {
		if _, err := exec.LookPath(command); err != nil {
			dialog.ShowError(fmt.Errorf("%s nao encontrado no PATH", command), a.window)
			return
		}
	}

	t := fyneterm.New()
	t.SetStartDir(workdir)
	go func() { _ = t.RunLocalShell() }()
	if command != "" {
		go func() {
			time.Sleep(500 * time.Millisecond)
			_, _ = t.Write([]byte(command + "\n"))
		}()
	}

	a.termInstances = append(a.termInstances, t)
	a.terminalSeq++
	label := fmt.Sprintf("%s %d", labelPrefix, a.terminalSeq)
	a.addBottomTab(label, t, t, true)
}

func (a *App) closeAllTerminals() {
	for _, t := range a.termInstances {
		t.Exit()
	}
	a.termInstances = nil
}

func (a *App) addBottomTab(title string, content fyne.CanvasObject, terminal *fyneterm.Terminal, closeable bool) {
	a.bottomTabItems = append(a.bottomTabItems, &bottomTabItem{
		title:     title,
		content:   content,
		terminal:  terminal,
		closeable: closeable,
	})
	a.selectBottomTab(len(a.bottomTabItems) - 1)
	a.refreshBottomTabBar()
}

func (a *App) selectBottomTab(index int) {
	if index < 0 || index >= len(a.bottomTabItems) {
		return
	}
	a.selectedBottom = index
	if a.bottomContent != nil {
		a.bottomContent.Objects = []fyne.CanvasObject{a.bottomTabItems[index].content}
		a.bottomContent.Refresh()
	}
	a.refreshBottomTabBar()
}

func (a *App) closeBottomTab(index int) {
	if index < 0 || index >= len(a.bottomTabItems) || !a.bottomTabItems[index].closeable {
		return
	}

	item := a.bottomTabItems[index]
	if item.terminal != nil {
		item.terminal.Exit()
		a.removeTerminalInstance(item.terminal)
	}

	a.bottomTabItems = append(a.bottomTabItems[:index], a.bottomTabItems[index+1:]...)
	if len(a.bottomTabItems) == 0 {
		a.selectedBottom = -1
		a.bottomContent.Objects = nil
		a.bottomContent.Refresh()
		a.refreshBottomTabBar()
		return
	}
	if a.selectedBottom >= len(a.bottomTabItems) {
		a.selectedBottom = len(a.bottomTabItems) - 1
	} else if index < a.selectedBottom {
		a.selectedBottom--
	}
	a.selectBottomTab(a.selectedBottom)
}

func (a *App) removeTerminalInstance(target *fyneterm.Terminal) {
	for index, terminal := range a.termInstances {
		if terminal == target {
			a.termInstances = append(a.termInstances[:index], a.termInstances[index+1:]...)
			return
		}
	}
}

func (a *App) refreshBottomTabBar() {
	if a.bottomTabBar == nil {
		return
	}

	objects := make([]fyne.CanvasObject, 0, len(a.bottomTabItems)*2+3)
	for index, item := range a.bottomTabItems {
		tabIndex := index
		tabButton := widget.NewButton(item.title, func() {
			a.selectBottomTab(tabIndex)
		})
		if index == a.selectedBottom {
			tabButton.Importance = widget.HighImportance
		} else {
			tabButton.Importance = widget.MediumImportance
		}
		if item.closeable {
			closeButton := widget.NewButtonWithIcon("", fynetheme.WindowCloseIcon(), func() {
				a.closeBottomTab(tabIndex)
			})
			objects = append(objects, container.NewHBox(tabButton, closeButton))
		} else {
			objects = append(objects, tabButton)
		}
	}

	objects = append(objects,
		widget.NewSeparator(),
		widget.NewButtonWithIcon("", lazyGitIcon(), a.addLazyGitTerminal),
		widget.NewButtonWithIcon("", lazyDockerIcon(), a.addLazyDockerTerminal),
		widget.NewButtonWithIcon("", fynetheme.ContentAddIcon(), a.addTerminal),
	)

	a.bottomTabBar.Objects = objects
	a.bottomTabBar.Refresh()
}

func (a *App) openExtensionsTypeDirectory(extensionType extensions.Type) {
	path := a.extensionsHome.Dir(extensionType)
	if err := os.MkdirAll(path, 0o755); err != nil {
		dialog.ShowError(err, a.window)
		return
	}

	go func(target string) {
		cmd := exec.Command("xdg-open", target)
		if err := cmd.Start(); err != nil {
			fyne.Do(func() {
				dialog.ShowError(err, a.window)
			})
			return
		}
		_ = cmd.Wait()
	}(path)
}

func (a *App) newExplorerTree() *widget.Tree {
	tree := widget.NewTree(
		a.fileTreeModel.Children,
		a.fileTreeModel.IsBranch,
		func(branch bool) fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(uid string, branch bool, node fyne.CanvasObject) {
			label := node.(*widget.Label)
			text := a.fileTreeModel.Label(uid)
			if uid == a.session.CurrentFile() {
				text = "● " + text
			}
			if badge, ok := a.gitStatusCache[uid]; ok {
				text += "  " + badge
			}
			label.SetText(text)
		},
	)
	tree.Root = workspace.RootNodeID
	tree.OnSelected = func(uid string) {
		if a.fileTreeModel.IsBranch(uid) {
			tree.ToggleBranch(uid)
			return
		}

		data, err := os.ReadFile(uid)
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}

		a.openFilePath(uid, data)
	}

	return tree
}

func (a *App) openFilePath(path string, data []byte) {
	a.ensureWorkspaceContains(path)
	a.session.Open(path)
	a.editor.SetText(string(data))
	a.updateWindowTitle()
	a.updateEditorHeader()
	a.updateSyntaxHighlight(true)
	a.refreshExplorer()
	a.revealCurrentFile()
}

func (a *App) ensureWorkspaceContains(path string) {
	if a.session.Contains(path) {
		return
	}

	root := filepath.Dir(path)
	a.session.SetWorkspaceRoot(root)
	a.fileTreeModel.SetRoot(root)
}

func (a *App) updateWindowTitle() {
	a.window.SetTitle(a.session.WindowTitle())
}

func (a *App) updateEditorHeader() {
	if a.session.CurrentFile() == "" {
		a.editorHeader.SetText("Sem arquivo aberto")
		return
	}

	a.editorHeader.SetText(a.session.CurrentFile())
}

func (a *App) refreshExplorer() {
	a.workspaceLabel.SetText(a.session.WorkspaceRoot())
	a.fileTree.Refresh()
	a.fileTree.OpenBranch(workspace.RootNodeID)
	if root := a.fileTreeModel.Root(); root != "" {
		a.fileTree.OpenBranch(root)
	}
}

func (a *App) revealCurrentFile() {
	currentFile := a.session.CurrentFile()
	if currentFile == "" {
		a.fileTree.UnselectAll()
		return
	}

	root := a.session.WorkspaceRoot()
	if root != "" {
		for _, branch := range branchChain(root, filepath.Dir(currentFile)) {
			a.fileTree.OpenBranch(branch)
		}
	}
	a.fileTree.Select(currentFile)
	a.fileTree.ScrollTo(currentFile)
}

func branchChain(root, target string) []string {
	if root == "" {
		return nil
	}

	chain := []string{root}
	if target == root {
		return chain
	}

	current := target
	var reverse []string
	for current != root {
		reverse = append(reverse, current)
		next := filepath.Dir(current)
		if next == current {
			break
		}
		current = next
	}

	for index := len(reverse) - 1; index >= 0; index-- {
		chain = append(chain, reverse[index])
	}

	return chain
}

func workingDirectory() string {
	current, err := os.Getwd()
	if err != nil {
		return "."
	}

	return current
}

func defaultExtensionsHome(workspaceRoot string) (*extensions.Home, error) {
	home, err := extensions.DefaultHome()
	if err != nil {
		home = extensions.NewHome(filepath.Join(workspaceRoot, ".mini-ide", "extensions"))
	}

	return home, home.Ensure()
}

func defaultSettingsStore() *settings.Store {
	configRoot, err := os.UserConfigDir()
	if err != nil {
		return settings.NewStore(filepath.Join(workingDirectory(), ".mini-ide", "settings.json"))
	}

	return settings.NewStore(filepath.Join(configRoot, "mini-ide", "settings.json"))
}

func (a *App) bootstrapTheme() {
	if err := a.applyThemeByID(a.currentThemeID); err != nil {
		a.startupErr = errors.Join(a.startupErr, err)
		a.currentThemeID = ideThemes.BuiltinSystemID
		if fallbackErr := a.applyThemeByID(a.currentThemeID); fallbackErr != nil {
			a.startupErr = errors.Join(a.startupErr, fallbackErr)
		}
	}
}

func (a *App) applyThemeByID(themeID string) error {
	descriptor, err := a.themeCatalog.Resolve(themeID)
	if err != nil {
		return err
	}

	a.fyneApp.Settings().SetTheme(descriptor.Theme)
	a.currentThemeID = descriptor.ID
	a.refreshSyntaxTheme()

	// Preserve all existing settings when updating theme ID.
	existing, _ := a.settingsStore.Load()
	existing.ThemeID = descriptor.ID
	if err := a.settingsStore.Save(existing); err != nil {
		return err
	}

	// Refresh the whole window so all widgets pick up the new theme colours.
	if content := a.window.Content(); content != nil {
		content.Refresh()
	}
	return nil
}

func (a *App) primaryEditorContent() fyne.CanvasObject {
	tabs := container.NewAppTabs(
		container.NewTabItem("Editor", a.editor),
		container.NewTabItem("Highlight", container.NewScroll(a.syntaxPreview)),
	)
	tabs.SetTabLocation(container.TabLocationTop)
	return tabs
}

func (a *App) updateSyntaxHighlight(parse bool) {
	if parse {
		lexer, _ := syntax.LexerForPath(a.session.CurrentFile())
		a.syntaxTokens = lexer.Lex(a.editor.Text)
	}
	syntax.ApplyTextGrid(a.syntaxPreview, a.editor.Text, a.syntaxTokens, a.syntaxStyles)
}

func (a *App) refreshSyntaxTheme() {
	switch a.currentThemeID {
	case ideThemes.BuiltinVSCodeLightID:
		a.syntaxStyles = syntax.Styles(syntax.DefaultLightTheme())
	default:
		a.syntaxStyles = syntax.Styles(syntax.DefaultDarkTheme())
	}
	if a.syntaxPreview != nil {
		a.updateSyntaxHighlight(false)
	}
}

func lazyGitIcon() fyne.Resource {
	return fynetheme.NewThemedResource(fyne.NewStaticResource("lazygit.svg", []byte(`
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
  <path fill="#000000" d="M7 3a3 3 0 1 0 1 5.83v6.34A3 3 0 1 0 10 18c0-.35-.06-.69-.17-1H16a5 5 0 0 0 5-5V8.83A3 3 0 1 0 19 6v6a3 3 0 0 1-3 3H9.83A3 3 0 0 0 10 14V8.83A3 3 0 0 0 7 3Zm0 2a1 1 0 1 1 0 2 1 1 0 0 1 0-2Zm12 0a1 1 0 1 1 0 2 1 1 0 0 1 0-2ZM7 17a1 1 0 1 1 0 2 1 1 0 0 1 0-2Z"/>
</svg>`)))
}

func lazyDockerIcon() fyne.Resource {
	return fynetheme.NewThemedResource(fyne.NewStaticResource("lazydocker.svg", []byte(`
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
  <path fill="#000000" d="M3 11h3V8h3v3h2V8h3v3h2V8h3v3h2a5 5 0 0 1-4.9 4H5.2A3.2 3.2 0 0 1 2 11.8V11h1Zm3 2H4.15a1.2 1.2 0 0 0 1.05 1h10.9a3 3 0 0 0 2.24-1H6Zm1-7h2v2H7V6Zm4 0h2v2h-2V6Zm4 0h2v2h-2V6Zm-4-3h2v2h-2V3Z"/>
  <path fill="#000000" d="M20.5 9.25c.7 0 1.25.55 1.25 1.25s-.55 1.25-1.25 1.25-1.25-.55-1.25-1.25.55-1.25 1.25-1.25Z"/>
</svg>`)))
}

func readAllAndClose(reader io.ReadCloser) ([]byte, error) {
	defer reader.Close()
	return io.ReadAll(reader)
}

func writeAllAndClose(writer io.WriteCloser, data []byte) error {
	if _, err := writer.Write(data); err != nil {
		_ = writer.Close()
		return err
	}

	return writer.Close()
}
