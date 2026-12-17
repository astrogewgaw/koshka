package app

import (
	"context"
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"github.com/astrogewgaw/koshka/data/prey"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

// The cat stalks its prey: hunt cat-alogs, showing how each hunt is going.
func Stalk(ctx context.Context, Base, Out string, Chosen []prey.Hunter, T prey.Tracks, W io.Writer) error {
	if !IsTerminal(W) {
		return StalkQuietly(ctx, Base, Out, Chosen, T, W)
	}

	ctx, Cancel := context.WithCancel(ctx)
	defer Cancel()
	S := Stalker{Hunters: Chosen, Events: map[string]prey.Event{}, Cancel: Cancel}
	S.Spinner = spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(SpinnerStyle))
	P := tea.NewProgram(S, tea.WithOutput(W), tea.WithContext(ctx))

	Done := make(chan error, 1)
	go func() {
		err := prey.Restock(ctx, Base, Out, Chosen, T, func(E prey.Event) { P.Send(E) })
		P.Send(StalkedMsg{err})
		Done <- err
	}()
	Final, err := P.Run()
	if err != nil && ctx.Err() == nil {
		return err
	}
	if err := <-Done; err != nil {
		return err
	}
	return Final.(Stalker).Verdict(Out, W)
}

// Hunt without the spinner, for pipes and logs.
func StalkQuietly(ctx context.Context, Base, Out string, Chosen []prey.Hunter, T prey.Tracks, W io.Writer) error {
	Failed := 0
	err := prey.Restock(ctx, Base, Out, Chosen, T, func(E prey.Event) {
		if E.Done {
			if E.Err != nil {
				Failed++
			}
			fmt.Fprintln(W, Tally(E))
		}
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(W, "🧶 Stashed in", Out)
	if Failed > 0 {
		return fmt.Errorf("%d of %d %s got away", Failed, len(Chosen), Plural(len(Chosen), "hunt"))
	}
	return nil
}

// One line about how a hunt went.
func Tally(E prey.Event) string {
	switch {
	case !E.Done:
		return fmt.Sprintf("Stalking %s...", E.Hunter.Name)
	case E.Err != nil:
		return fmt.Sprintf("🙀 %s got away: %v", Capitalize(E.Hunter.Name), E.Err)
	default:
		return fmt.Sprintf("😼 Caught %d %s from %s.", E.Catch.Count, E.Hunter.Catalog, E.Hunter.Name)
	}
}

func Capitalize(S string) string {
	if S == "" {
		return S
	}
	R := []rune(S)
	return strings.ToUpper(string(R[0])) + string(R[1:])
}

type StalkedMsg struct{ Err error }

// The hunt, as a tiny Bubble Tea program.
type Stalker struct {
	Hunters []prey.Hunter
	Events  map[string]prey.Event
	Spinner spinner.Model
	Cancel  context.CancelFunc
	Done    bool
}

func (S Stalker) Init() tea.Cmd { return S.Spinner.Tick }

func (S Stalker) Update(Msg tea.Msg) (tea.Model, tea.Cmd) {
	switch Msg := Msg.(type) {
	case prey.Event:
		S.Events[Msg.Hunter.Catalog] = Msg
	case StalkedMsg:
		S.Done = true
		return S, tea.Quit
	case tea.KeyPressMsg:
		if Msg.String() == "ctrl+c" || Msg.String() == "q" {
			S.Cancel()
			return S, tea.Quit
		}
	case spinner.TickMsg:
		var Cmd tea.Cmd
		S.Spinner, Cmd = S.Spinner.Update(Msg)
		return S, Cmd
	}
	return S, nil
}

func (S Stalker) View() tea.View {
	var Lines []string
	for _, H := range S.Hunters {
		E, Started := S.Events[H.Catalog]
		switch {
		case !Started:
			Lines = append(Lines, lip.NewStyle().Foreground(lip.Color(C3)).Render("  Waiting to stalk "+H.Name+"..."))
		case !E.Done:
			Lines = append(Lines, S.Spinner.View()+" "+Tally(E))
		default:
			Lines = append(Lines, Tally(E))
		}
	}
	return tea.NewView(strings.Join(Lines, "\n") + "\n")
}

// How the whole hunt went.
func (S Stalker) Verdict(Out string, W io.Writer) error {
	Failed := 0
	for _, E := range S.Events {
		if E.Done && E.Err != nil {
			Failed++
		}
	}
	fmt.Fprintln(W, "🧶 Stashed in", Out)
	if Failed > 0 {
		return fmt.Errorf("%d of %d %s got away", Failed, len(S.Hunters), Plural(len(S.Hunters), "hunt"))
	}
	return nil
}
