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

	"mini-ide/internal/extensions"
	"mini-ide/internal/git"
	"mini-ide/internal/runner"
	"mini-ide/internal/settings"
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
	output         *widget.Entry
	editorHeader   *widget.Label
	workspaceLabel *widget.Label
	fileTree       *widget.Tree
	bottomTabs     *container.AppTabs
	termInstances  []*fyneterm.Terminal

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
	runner         *runner.GoRunner
	startupErr     error
}

func Run() {
	newApp().run()
}

func newApp() *App {
	fyneInstance := fyneapp.New()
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
	a.editorSplitWrap = container.NewMax(a.editor)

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

	consoleTab := container.NewTabItem("Console", container.NewScroll(a.output))
	problemsTab := container.NewTabItem("Problemas", container.NewCenter(problemsLabel))
	a.bottomTabs = container.NewAppTabs(consoleTab, problemsTab)
	a.bottomTabs.SetTabLocation(container.TabLocationTop)

	// Small icon-only "+" button sits to the right of the tab row.
	addTermBtn := widget.NewButtonWithIcon("", fynetheme.ContentAddIcon(), a.addTerminal)
	bottomPanel := container.NewBorder(nil, nil, nil, addTermBtn, a.bottomTabs)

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
		split := container.NewHSplit(a.editor, a.secondaryEditor)
		split.Offset = 0.5
		a.editorSplitWrap.Objects = []fyne.CanvasObject{split}
	} else {
		a.editorSplitWrap.Objects = []fyne.CanvasObject{a.editor}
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
	a.editor.SetText("")
	a.session.Reset()
	a.updateWindowTitle()
	a.updateEditorHeader()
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
	)

	win.SetContent(container.NewPadded(content))
	win.Resize(fyne.NewSize(480, 260))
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
	workdir := a.session.WorkspaceRoot()
	if workdir == "" {
		workdir, _ = os.Getwd()
	}

	t := fyneterm.New()
	t.SetStartDir(workdir)
	go func() { _ = t.RunLocalShell() }()

	a.termInstances = append(a.termInstances, t)
	label := fmt.Sprintf("terminal %d", len(a.termInstances))
	tab := container.NewTabItem(label, t)
	a.bottomTabs.Append(tab)
	a.bottomTabs.Select(tab)
}

func (a *App) closeAllTerminals() {
	for _, t := range a.termInstances {
		t.Exit()
	}
	a.termInstances = nil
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
	a.editor.SetText(string(data))
	a.session.Open(path)
	a.updateWindowTitle()
	a.updateEditorHeader()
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

