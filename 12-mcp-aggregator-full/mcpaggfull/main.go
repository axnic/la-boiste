// Command mcpaggfull runs the full aggregator experimentations: sessions for
// each client, prompts, completions, logging, progress, cancellation and the
// requests of the servers (sampling, roots, elicitation).
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "12-mcp-aggregator-full-mcpaggfull"}) }
