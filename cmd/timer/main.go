package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"timer/internal/timerservice"
	"timer/internal/timerui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var targetDuration time.Duration

	if len(os.Args) > 1 {
		d, err := time.ParseDuration(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка: неверный формат времени: %q (примеры: 30s, 1m, 2h)\n", os.Args[1])
			os.Exit(1)
		}
		targetDuration = d
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	var wg sync.WaitGroup

	timerService := timerservice.New(1 * time.Second)

	wg.Add(1)
	go func() {
		defer wg.Done()
		timerService.Run(ctx)
	}()

	isAuto := targetDuration > 0

	if isAuto {
		timerService.Start(targetDuration)
	}

	tuiModel := timerui.NewTimerUIModel(timerService, isAuto)

	p := tea.NewProgram(tuiModel, tea.WithContext(ctx))

	if _, err := p.Run(); err != nil {
		fmt.Printf("TUI exited with error %v", err)
	}

	cancel()

	wg.Wait()
}
