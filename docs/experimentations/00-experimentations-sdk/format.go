package experiment

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// lineHandler is the slog.Handler of every log file and of the --verbose
// stream. It writes one line per message line, in this format:
//
//	[+S][lvl][domain][tx][step] <message> <data>
//
// A line matches this regexp:
//
//	^\[\+\d+\.\d{3}s\]\[(D|I|W|E|F)\]\[[^\]]+\]\[[^\]]+\]\[[^\]]+\] .*$
//
// The fields are:
//
// +S: the time since the start of the run, in seconds with 3 decimals. All
// files share the same start, so their lines can be merged and sorted.
//
// lvl: one letter, D (debug), I (info), W (warn), E (error) or F (fatal:
// LevelFatal and above, always written, whatever --log-level).
//
// domain and tx: the domain and the ID of the experimentation, or "-" in
// run.txt.
//
// step: the step or phase that is running (setup, run, teardown, or the name
// given to E.Step), or "-".
//
// message: free text. A message with several lines (a panic stack) gives one
// log line per message line, each with the same prefix.
//
// data: the attributes, written after the message (on its last line) as
// key=value pairs. A value that is empty or has a space, a quote or "=" is
// quoted with strconv.Quote.
//
// Groups (slog.WithGroup) are not supported: attributes are written flat.
// The handler is safe for concurrent use.
type lineHandler struct {
	mu         *sync.Mutex // shared by the handlers made with WithAttrs
	step       *string     // current step, shared like mu, guarded by mu
	w          io.Writer
	level      slog.Level
	epoch      time.Time
	domain, tx string
	attrs      []slog.Attr
}

func newLineHandler(w io.Writer, level slog.Level, epoch time.Time, domain, tx string) *lineHandler {
	step := "-"
	return &lineHandler{mu: &sync.Mutex{}, step: &step, w: w, level: level, epoch: epoch, domain: domain, tx: tx}
}

// setStep changes the step written in the next lines and returns the
// previous one, so the caller can restore it.
func (h *lineHandler) setStep(name string) (previous string) {
	name = strings.NewReplacer("\n", " ", "]", ")").Replace(name)
	if name == "" {
		name = "-"
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	previous, *h.step = *h.step, name
	return previous
}

func (h *lineHandler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= h.level || l >= LevelFatal
}

// LevelFatal is the level of the lines that tell that the run or an
// experimentation is unusable: invalid configuration, failed Requires, a
// recovered panic. It is above slog.LevelError and always written.
const LevelFatal = slog.LevelError + 4

// levelLetter returns the one-letter name of a level.
func levelLetter(l slog.Level) string {
	switch {
	case l >= LevelFatal:
		return "F"
	case l >= slog.LevelError:
		return "E"
	case l >= slog.LevelWarn:
		return "W"
	case l >= slog.LevelInfo:
		return "I"
	}
	return "D"
}

func (h *lineHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	c := *h
	c.attrs = append(slices.Clone(h.attrs), attrs...)
	return &c
}

func (h *lineHandler) WithGroup(string) slog.Handler { return h }

func (h *lineHandler) Handle(_ context.Context, r slog.Record) error {
	var data strings.Builder
	for _, a := range h.attrs {
		writeAttr(&data, "", a)
	}
	r.Attrs(func(a slog.Attr) bool { writeAttr(&data, "", a); return true })

	h.mu.Lock()
	defer h.mu.Unlock()
	prefix := fmt.Sprintf("[+%.3fs][%s][%s][%s][%s] ", r.Time.Sub(h.epoch).Seconds(), levelLetter(r.Level), dash(h.domain), dash(h.tx), *h.step)
	lines := strings.Split(strings.TrimRight(r.Message, "\n"), "\n")
	var b strings.Builder
	for i, l := range lines {
		b.WriteString(prefix + l)
		if i == len(lines)-1 {
			b.WriteString(data.String())
		}
		b.WriteByte('\n')
	}
	_, err := io.WriteString(h.w, b.String()) // one Write: lines of one record stay together
	return err
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// writeAttr appends " key=value" to b; group attributes are flattened as
// group.key.
func writeAttr(b *strings.Builder, prefix string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		for _, g := range a.Value.Group() {
			writeAttr(b, prefix+a.Key+".", g)
		}
		return
	}
	v := a.Value.String()
	if v == "" || strings.ContainsFunc(v, func(r rune) bool { return r <= ' ' || r == '"' || r == '=' || r == 0x7f }) {
		v = strconv.Quote(v)
	}
	b.WriteString(" " + prefix + a.Key + "=" + v)
}
