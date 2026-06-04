package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/OnlineChef/pi-subagents-fork/cinematic-renderer/internal/widget"
)

func main() {
	scenario := flag.String("scenario", "dashboard", "showcase scenario: dashboard, mixed, idle")
	width := flag.Int("width", 100, "terminal width in cells")
	height := flag.Int("height", 28, "terminal height in cells")
	frame := flag.Int("frame", -1, "plasma animation frame (-1 = scenario default)")
	list := flag.Bool("list", false, "list available scenarios")
	flag.Parse()

	demos := widget.DemoPayloads()
	if *list {
		for name := range demos {
			fmt.Fprintln(os.Stderr, name)
		}
		return
	}

	payload, ok := demos[*scenario]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown scenario %q (use -list)\n", *scenario)
		os.Exit(1)
	}

	frameVal := *frame
	if frameVal < 0 {
		frameVal = widget.FrameForScenario(*scenario)
	}
	m := widget.ShowcaseModel(payload, *width, *height, frameVal)
	_, _ = fmt.Fprint(os.Stdout, m.View())
}