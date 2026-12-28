package daemon

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"

	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
)

// fakeService records its calls in a shared journal.
type fakeService struct {
	name     string
	startErr error
	journal  *[]string
}

func (s *fakeService) Name() string { return s.name }

func (s *fakeService) Start(context.Context) ([]sandbox.Route, error) {
	*s.journal = append(*s.journal, "start "+s.name)
	if s.startErr != nil {
		return nil, s.startErr
	}

	return []sandbox.Route{{HostSocket: s.name + ".sock"}}, nil
}

func (s *fakeService) Provision(context.Context, *sandbox.Guest, bool) error { return nil }

func (s *fakeService) Close() { *s.journal = append(*s.journal, "close "+s.name) }

func TestStartServicesClosesStartedOnesOnError(t *testing.T) {
	var journal []string

	errBoom := errors.New("boom")
	svcs := []Service{
		&fakeService{name: "a", journal: &journal},
		&fakeService{name: "b", journal: &journal},
		&fakeService{name: "c", startErr: errBoom, journal: &journal},
		&fakeService{name: "d", journal: &journal},
	}

	_, err := startServices(t.Context(), svcs)
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, expected %v", err, errBoom)
	}

	expected := []string{"start a", "start b", "start c", "close b", "close a"}
	if !slices.Equal(journal, expected) {
		t.Errorf("journal = %v, expected %v", journal, expected)
	}
}

func TestStartServicesReturnsRoutesInOrder(t *testing.T) {
	var journal []string

	svcs := []Service{
		&fakeService{name: "a", journal: &journal},
		&fakeService{name: "b", journal: &journal},
	}

	routes, err := startServices(t.Context(), svcs)
	if err != nil {
		t.Fatal(err)
	}

	if len(routes) != 2 || routes[0].HostSocket != "a.sock" || routes[1].HostSocket != "b.sock" {
		t.Errorf("routes = %+v", routes)
	}

	closeServices(svcs)

	expected := []string{"start a", "start b", "close b", "close a"}
	if !slices.Equal(journal, expected) {
		t.Errorf("journal = %v, expected %v", journal, expected)
	}
}

// The ready file exists while the sandbox is ready, and goes when it is not.
func TestPublishReady(t *testing.T) {
	t.Parallel()

	d := state.Dir(t.TempDir())
	log := slog.New(slog.DiscardHandler)

	publishReady(log, d, nil)

	if !d.Exists(state.Ready) {
		t.Fatal("no ready file once the sandbox is ready")
	}

	publishReady(log, d, errors.New("provision failed"))

	if d.Exists(state.Ready) {
		t.Error("the ready file stays after a failure")
	}
}

func TestFailuresPublish(t *testing.T) {
	d := state.Dir(t.TempDir())
	f := &failures{}
	a, b := errors.New("a"), errors.New("b")

	for i, tt := range []struct {
		err  error
		want bool
	}{{a, false}, {a, false}, {a, true}, {a, true}, {b, false}, {b, false}, {b, true}, {nil, false}} {
		f.publish(d, tt.err)

		if got := d.Exists(state.StartError); got != tt.want {
			t.Errorf("try %d: file = %v, want %v", i, got, tt.want)
		}
	}
}
