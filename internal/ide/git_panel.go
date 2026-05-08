package ide

import (
	"fmt"
	"os/exec"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mini-ide/internal/git"
)

// buildGitPanel builds the Source Control sidebar panel for the given repo.
func (a *App) buildGitPanel(repo *git.Repo) fyne.CanvasObject {
	branchLabel := widget.NewLabel("")
	branchLabel.TextStyle = fyne.TextStyle{Bold: true}

	var fileStatuses []git.FileStatus

	statusList := widget.NewList(
		func() int { return len(fileStatuses) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if id >= len(fileStatuses) {
				return
			}
			fs := fileStatuses[id]
			rel := fs.Path
			rootLen := len(repo.Root())
			if len(rel) > rootLen+1 {
				rel = fs.Path[rootLen+1:]
			}
			o.(*widget.Label).SetText(fmt.Sprintf("[%s]  %s", fs.Label(), rel))
		},
	)

	commitMsg := widget.NewMultiLineEntry()
	commitMsg.SetPlaceHolder("Mensagem do commit...")
	commitMsg.SetMinRowsVisible(3)

	statusInfo := widget.NewLabel("")
	statusInfo.Wrapping = fyne.TextWrapWord

	// refresh reloads git status and updates all panel widgets.
	refresh := func() {
		statuses, err := repo.Status()
		if err != nil {
			statusInfo.SetText("Erro: " + err.Error())
			return
		}
		fileStatuses = statuses
		statusList.Refresh()

		if b, err := repo.Branch(); err == nil {
			branchLabel.SetText("⎇  " + b)
		}
		if len(statuses) == 0 {
			statusInfo.SetText("Sem alterações.")
		} else {
			statusInfo.SetText(fmt.Sprintf("%d arquivo(s) com alterações", len(statuses)))
		}
		a.loadGitStatus() // sync file tree badges
	}
	refresh()

	stageAllBtn := widget.NewButtonWithIcon("Stage All", fynetheme.ConfirmIcon(), func() {
		if err := repo.StageAll(); err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		refresh()
	})

	commitBtn := widget.NewButtonWithIcon("Commit", fynetheme.DocumentSaveIcon(), func() {
		if err := repo.Commit(commitMsg.Text); err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		commitMsg.SetText("")
		statusInfo.SetText("Commit realizado.")
		refresh()
	})

	pushBtn := widget.NewButtonWithIcon("Push", fynetheme.UploadIcon(), func() {
		go func() {
			out, err := repo.Push()
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(fmt.Errorf("push: %v\n%s", err, out), a.window)
					return
				}
				statusInfo.SetText("Push realizado.")
			})
		}()
	})

	pullBtn := widget.NewButtonWithIcon("Pull", fynetheme.DownloadIcon(), func() {
		go func() {
			out, err := repo.Pull()
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(fmt.Errorf("pull: %v\n%s", err, out), a.window)
					return
				}
				statusInfo.SetText("Pull realizado.")
				refresh()
			})
		}()
	})

	gitTitle := widget.NewLabel("GIT")
	gitTitle.TextStyle = fyne.TextStyle{Bold: true}

	header := container.NewBorder(
		nil, nil,
		gitTitle,
		widget.NewButtonWithIcon("", fynetheme.ViewRefreshIcon(), refresh),
		branchLabel,
	)

	return container.NewBorder(
		container.NewVBox(header, widget.NewSeparator(), statusInfo, widget.NewLabel("Alterações:")),
		container.NewVBox(
			widget.NewSeparator(),
			commitMsg,
			container.NewGridWithColumns(2, stageAllBtn, commitBtn, pullBtn, pushBtn),
		),
		nil, nil,
		container.NewScroll(statusList),
	)
}

// buildNoGitPanel shows a prompt to initialise a git repository in the workspace.
func (a *App) buildNoGitPanel() fyne.CanvasObject {
	msg := widget.NewLabel("Esta pasta não é um repositório Git.")
	msg.Wrapping = fyne.TextWrapWord

	initBtn := widget.NewButton("Inicializar Repositório Git", func() {
		root := a.session.WorkspaceRoot()
		go func() {
			cmd := exec.Command("git", "init", root)
			if err := cmd.Run(); err != nil {
				fyne.Do(func() { dialog.ShowError(err, a.window) })
				return
			}
			fyne.Do(func() { a.showSidebarView("git") })
		}()
	})

	title := widget.NewLabel("GIT")
	title.TextStyle = fyne.TextStyle{Bold: true}

	return container.NewBorder(
		container.NewVBox(title, widget.NewSeparator()),
		nil, nil, nil,
		container.NewCenter(container.NewVBox(msg, initBtn)),
	)
}
