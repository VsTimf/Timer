package timerservice

import (
	"context"
	"time"
)

type cmd int

const (
	startCmd cmd = iota
	pauseCmd
	resumeCmd
	stopCmd
)

type timerCommand struct {
	command cmd
	d       time.Duration
}

type TimerEvent struct {
	Remaining time.Duration
	IsPaused  bool
	IsDone    bool
}

type Timer struct {
	initialValue time.Duration
	remaining    time.Duration
	deadline     time.Time

	notificationPeriod time.Duration

	isRunning bool
	isPaused  bool

	cmdChan   chan timerCommand
	eventChan chan TimerEvent
}

func New(notificationPeriod time.Duration) *Timer {

	if notificationPeriod <= 0 {
		panic("notificationPeriod should be greater than zero")
	}

	return &Timer{
		notificationPeriod: notificationPeriod,
		cmdChan:            make(chan timerCommand, 2),
		eventChan:          make(chan TimerEvent, 1),
	}
}

func (t *Timer) Run(ctx context.Context) {

	ticker := time.NewTicker(t.notificationPeriod)
	defer ticker.Stop()
	ticker.Stop()

	for {
		select {

		case <-ctx.Done():
			return

		case cmd := <-t.cmdChan:
			switch cmd.command {

			case startCmd:
				t.isRunning = true
				t.isPaused = false

				t.deadline = time.Now().Add(cmd.d)
				t.remaining = time.Until(t.deadline)
				ticker.Reset(t.notificationPeriod)

				t.emitTickEvent(TimerEvent{Remaining: t.remaining})

			case pauseCmd:
				if t.isRunning && !t.isPaused {
					t.remaining = time.Until(t.deadline)
					t.isPaused = true
					ticker.Stop()

					t.emitTickEvent(TimerEvent{Remaining: t.remaining, IsPaused: true})
				}

			case resumeCmd:
				if t.isPaused == true {
					t.deadline = time.Now().Add(t.remaining)
					t.isPaused = false
					ticker.Reset(t.notificationPeriod)

					t.emitTickEvent(TimerEvent{Remaining: t.remaining, IsPaused: false})
				}

			case stopCmd:
				t.isRunning = false
				t.isPaused = false
				ticker.Stop()

				t.emitTickEvent(TimerEvent{Remaining: 0})
			}

		case <-ticker.C:
			t.remaining = time.Until(t.deadline)

			if t.remaining > 0 {
				t.emitTickEvent(TimerEvent{Remaining: t.remaining, IsPaused: t.isPaused, IsDone: false})
			} else {
				t.isRunning = false
				ticker.Stop()

				t.emitTickEvent(TimerEvent{IsDone: true})
			}
		}
	}
}

func (t *Timer) Start(d time.Duration) {
	t.cmdChan <- timerCommand{command: startCmd, d: d}
}

func (t *Timer) Pause() {
	t.cmdChan <- timerCommand{command: pauseCmd}
}

func (t *Timer) Resume() {
	t.cmdChan <- timerCommand{command: resumeCmd}
}

func (t *Timer) Stop() {
	t.cmdChan <- timerCommand{command: stopCmd}
}

func (t *Timer) Events() <-chan TimerEvent {
	return t.eventChan
}

func (t *Timer) emitTickEvent(e TimerEvent) {
	select {
	case t.eventChan <- e:

	default:
		select {
		case <-t.eventChan:
		default:
		}

		select {
		case t.eventChan <- e:
		default:
		}
	}
}
