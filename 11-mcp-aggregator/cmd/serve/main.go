// Command serve starts the two VMs and the aggregator on 127.0.0.1:4483, for
// the manual step with a real agent. Ctrl+C stops it and removes the VMs.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"la-boiste/experimentations/mcpagg/internal/stack"
)

type logger struct{}

func (logger) Log(f string, a ...any)  { log.Printf(f, a...) }
func (logger) Warn(f string, a ...any) { log.Printf("warn: "+f, a...) }

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	s, err := stack.Up(ctx, logger{}, "lbsec-serve-not-a-secret")
	defer s.Down(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	s.Log = log.Printf
	if err := s.StartAggregator("127.0.0.1:4483"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("aggregator: http://127.0.0.1:4483/mcp")
	<-ctx.Done()
}
