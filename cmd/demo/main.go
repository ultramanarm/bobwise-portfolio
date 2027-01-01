// The portfolio entry point accepts only the authored, embedded synthetic fixture.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"bobwise/internal/demo"
	"bobwise/internal/model"
	"bobwise/internal/recommend"
)

func main() {
	scanner := bufio.NewScanner(strings.NewReader(demo.Log))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	encoder := json.NewEncoder(os.Stdout)
	sequence := 0
	for scanner.Scan() {
		var event struct {
			Label string      `json:"label"`
			State model.State `json:"state"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			fmt.Fprintln(os.Stderr, "Malformed embedded fixture:", err)
			os.Exit(1)
		}
		if event.State.GameBuild != "synthetic-1" || event.State.CardBuild != "synthetic-1" {
			fmt.Fprintln(os.Stderr, "Refusing non-demo build")
			os.Exit(1)
		}
		sequence++
		if err := encoder.Encode(struct {
			Label string      `json:"label"`
			Frame model.Frame `json:"frame"`
		}{event.Label, recommend.Evaluate(event.State, "demo", true, sequence)}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
