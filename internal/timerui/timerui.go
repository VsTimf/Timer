package timerui

import (
	"fmt"
	"time"
	"timer/internal/timerservice"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type timerState int

const (
	idle timerState = iota
	countdown
	paused
	stopped
	finished
)

type TimerUIModel struct {
	state   timerState
	service *timerservice.Timer

	count     int
	remaining time.Duration

	autoMode bool // true, если запустили из командной строки
}

func NewTimerUIModel(tservice *timerservice.Timer, isAuto bool) tea.Model {
	return &TimerUIModel{
		service:  tservice,
		count:    30,
		autoMode: isAuto,
	}
}

func (ui *TimerUIModel) Init() tea.Cmd {
	return waitForTimerEvent(ui.service.Events())
}

func (ui *TimerUIModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyMsg:

		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return ui, tea.Quit
		}

		switch ui.state {
		case idle:
			ui.updateIdleKeyAction(msg.String())

		case countdown:
			ui.updateCountdownKeyAction(msg.String())

		case paused:
			ui.updatePausedKeyAction(msg.String())

		case stopped:
			ui.updateStoppedKeyAction(msg.String())

		case finished:
			ui.updateFinishedKeyAction(msg.String())
		}

	case timerservice.TimerEvent:
		ui.updateOnTimerEvent(msg)
		return ui, waitForTimerEvent(ui.service.Events())
	}

	return ui, nil
}

func (ui *TimerUIModel) updateIdleKeyAction(key string) {

	switch key {
	case "up":
		ui.count++

	case "down":
		if ui.count > 1 {
			ui.count--
		}

	case "s":
		ui.remaining = time.Duration(ui.count) * time.Second
		ui.state = countdown
		ui.service.Start(ui.remaining)
	}
}

func (ui *TimerUIModel) updateCountdownKeyAction(key string) {

	switch key {
	case "p":
		ui.service.Pause()
	case "s":
		ui.service.Stop()
	case "r":
		ui.remaining = time.Duration(ui.count) * time.Second
		ui.service.Start(ui.remaining)
	}
}

func (ui *TimerUIModel) updatePausedKeyAction(key string) {

	switch key {
	case "p":
		ui.service.Resume()
	case "s":
		ui.service.Stop()
	case "r":
		ui.remaining = time.Duration(ui.count) * time.Second
		ui.service.Start(ui.remaining)
	}
}

func (ui *TimerUIModel) updateStoppedKeyAction(key string) {

	switch key {
	case "r": //reset
		ui.state = idle
	case "s": //start
		ui.remaining = time.Duration(ui.count) * time.Second
		ui.service.Start(ui.remaining)
	}
}

func (ui *TimerUIModel) updateFinishedKeyAction(key string) {

	switch key {
	case "r": //reset
		ui.state = idle
	case "s": //start
		ui.remaining = time.Duration(ui.count) * time.Second
		ui.service.Start(ui.remaining)
	}
}

func (ui *TimerUIModel) updateOnTimerEvent(event timerservice.TimerEvent) {

	ui.remaining = event.Remaining

	if event.IsDone {
		ui.state = finished
		return
	}

	if event.IsPaused {
		ui.state = paused
		return
	}

	if ui.remaining > 0 {
		ui.state = countdown
		return
	}

	ui.state = stopped
}

func (ui *TimerUIModel) View() string {

	var bodycontent string

	// Панель таймера
	switch ui.state {
	case idle:
		bodycontent = fmt.Sprintf("> %ds", ui.count)

	case countdown:
		bodycontent = fmt.Sprintf("⏱ %v", ui.remaining.Round(time.Second))

	case paused:
		bodycontent = fmt.Sprintf("# %v", ui.remaining.Round(time.Second))

	case stopped:
		bodycontent = "STOPPED"

	case finished:
		bodycontent = "FINISHED"
	}

	body := timerBoxStyle.Render(bodycontent)

	return lipgloss.JoinVertical(lipgloss.Left, body)
}

func waitForTimerEvent(sub <-chan timerservice.TimerEvent) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-sub
		if !ok {
			return nil
		}
		return event
	}
}

var timerBoxStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("#ff6b2b")). // Неоново-зеленый
	Align(lipgloss.Center)
