// dataset-export turns explicit analysis JSON files into versioned CSV tables.
package main

import (
	"flag"
	"fmt"
	"github.com/wnc-replay/replay-tool/dataset"
	"os"
)

func main() {
	out := flag.String("out", "", "new output directory (must not exist)")
	version := flag.String("parser-version", "", "known producing parser version/commit; omit if unknown")
	limit := flag.Float64("coordinate-limit", 1000, "absolute XYZ sanity bound (not geometry validation)")
	flag.Parse()
	r, e := dataset.Export(flag.Args(), dataset.Options{OutputDir: *out, ParserVersion: *version, CoordinateLimit: *limit})
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	fmt.Printf("Exported %d rounds, %d players, %d player observations, %d entity observations; rejected %d inputs; quarantined %d positions. See %s/quality_report.json\n", r.AcceptedRounds, r.PlayerRows, r.PlayerObservations, r.EntityObservations, r.RejectedInputs, r.InvalidPositions, *out)
	if r.RejectedInputs > 0 || r.AcceptedRounds == 0 {
		os.Exit(2)
	}
}
