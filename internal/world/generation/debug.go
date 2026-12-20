package generation

import (
	"fmt"
	"strings"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

var debugRouteColors = [...]string{
	"#ef6262",
	"#629cef",
	"#65cf91",
	"#e3c45e",
	"#b58aeb",
	"#58cdd6",
}

func PuzzleDebugSVG(
	cfg Config,
	routeNumber int,
	maxReflections int,
) ([]byte, error) {
	var debug puzzleDebug

	w, err := generate(cfg, &debug)
	if err != nil {
		return nil, err
	}

	if routeNumber < 0 || routeNumber > len(debug.routes) {
		return nil, fmt.Errorf(
			"route must be between 0 and %d",
			len(debug.routes),
		)
	}

	var svg strings.Builder

	fmt.Fprintf(
		&svg,
		`<svg xmlns="http://www.w3.org/2000/svg"
		 width="%d" height="%d"
		 viewBox="0 -2 %d %d">`,
		w.Width*24,
		(w.Height+2)*24,
		w.Width,
		w.Height+2,
	)

	fmt.Fprintf(
		&svg,
		`<rect x="0" y="-2" width="%d"
		 height="%d" fill="#101216"/>`,
		w.Width,
		w.Height+2,
	)

	title := fmt.Sprintf(
		"Seed %d | Effective seed %d | %d players",
		cfg.Seed,
		debug.effectiveSeed,
		cfg.PlayerCount,
	)

	if routeNumber > 0 {
		route := debug.routes[routeNumber-1]

		title += fmt.Sprintf(
			" | Route %d: %d tiles, %d mirrors",
			routeNumber,
			len(route.path)-1,
			len(route.mirrors),
		)
	} else {
		title += " | Intended route overview"
	}

	fmt.Fprintf(
		&svg,
		`<text x="0.5" y="-0.7" font-size="0.65"
		 font-family="monospace" fill="white">%s</text>`,
		title,
	)

	// Terrain and prop occupancy.
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			pos := world.Position{X: x, Y: y}

			fill := "#454a53"

			if w.At(pos) == world.Floor {
				fill = "#1b2027"
			}

			if w.HasProp(pos) {
				if w.IsWalkable(pos) {
					fill = "#594c36"
				} else {
					fill = "#754b4b"
				}
			}

			fmt.Fprintf(
				&svg,
				`<rect x="%d" y="%d" width="1"
				 height="1" fill="%s"
				 stroke="#101216" stroke-width="0.025"/>`,
				x, y, fill,
			)
		}
	}

	// Draw the intended path geometry.
	for slot, route := range debug.routes {
		if routeNumber != 0 && routeNumber != slot+1 {
			continue
		}

		clr := debugRouteColors[slot]

		fmt.Fprintf(
			&svg,
			`<polyline fill="none" stroke="%s"
			 stroke-width="0.12" stroke-linejoin="round"
			 stroke-linecap="round" points="`,
			clr,
		)

		for _, pos := range route.path {
			fmt.Fprintf(
				&svg,
				"%.1f,%.1f ",
				float64(pos.X)+0.5,
				float64(pos.Y)+0.5,
			)
		}

		svg.WriteString(`"/>`)
	}

	if maxReflections >= 0 {
		drawShortcuts(
			&svg,
			w,
			debug.routes,
			routeNumber,
			maxReflections,
		)
	}

	// Required mirror settings for an individual route.
	required := make(
		map[world.Position]world.MirrorOrientation,
	)

	if routeNumber > 0 {
		route := debug.routes[routeNumber-1]

		for _, mirror := range route.mirrors {
			required[mirror.Position] = mirror.Orientation
		}
	}

	// Draw mirrors without modifying the generated world.
	for _, mirror := range w.Mirrors {
		orientation := mirror.Orientation
		clr := "#a5adb7"

		x := float64(mirror.Position.X) + 0.5
		y := float64(mirror.Position.Y) + 0.5

		if solved, ok := required[mirror.Position]; ok {
			if orientation != solved {
				// Highlight mirrors which started incorrect.
				fmt.Fprintf(
					&svg,
					`<circle cx="%.2f" cy="%.2f"
					 r="0.42" fill="none"
					 stroke="#f6a64c"
					 stroke-width="0.06"/>`,
					x, y,
				)
			}

			orientation = solved
			clr = debugRouteColors[routeNumber-1]
		}

		a, b := orientation.Sides()

		for _, side := range []world.Direction{a, b} {
			offset := side.Offset()

			fmt.Fprintf(
				&svg,
				`<line x1="%.2f" y1="%.2f"
				 x2="%.2f" y2="%.2f"
				 stroke="%s" stroke-width="0.09"
				 stroke-linecap="round"/>`,
				x,
				y,
				x+float64(offset.X)*0.33,
				y+float64(offset.Y)*0.33,
				clr,
			)
		}
	}

	drawMarker := func(
		pos world.Position,
		label string,
		clr string,
	) {
		x := float64(pos.X) + 0.5
		y := float64(pos.Y) + 0.5

		fmt.Fprintf(
			&svg,
			`<circle cx="%.2f" cy="%.2f" r="0.42"
			 fill="%s"/>
			 <text x="%.2f" y="%.2f"
			 text-anchor="middle"
			 dominant-baseline="central"
			 font-family="monospace"
			 font-size="0.45"
			 font-weight="bold"
			 fill="#101216">%s</text>`,
			x, y, clr,
			x, y, label,
		)
	}

	// Intended and decoy emitters.
	for i, emitter := range w.Emitters {
		label := fmt.Sprintf("D%d", i-len(debug.routes)+1)
		clr := "#abb0b8"

		if i < len(debug.routes) {
			label = fmt.Sprintf("E%d", i+1)
			clr = debugRouteColors[i]
		}

		drawMarker(emitter.Position, label, clr)
	}

	// Switches.
	for _, receiver := range w.Switches {
		drawMarker(
			receiver.Position,
			fmt.Sprintf("S%d", receiver.OwnerSlot+1),
			debugRouteColors[receiver.OwnerSlot],
		)
	}

	// Player spawns.
	for slot, pos := range w.Spawns {
		drawMarker(
			pos,
			fmt.Sprintf("P%d", slot+1),
			debugRouteColors[slot],
		)
	}

	// Exit.
	drawMarker(w.Exit.Position, "X", "#eeeeee")

	svg.WriteString("</svg>")

	return []byte(svg.String()), nil
}

func requiredMirrorChanges(w *world.World, route world.WinningRoute) int {
	changes := 0

	for _, setting := range route.Mirrors {
		current := w.Mirrors[setting.Index].Orientation

		if current != setting.Orientation {
			changes++
		}
	}

	return changes
}

func drawShortcuts(
	svg *strings.Builder,
	w *world.World,
	routes []puzzleRoute,
	routeNumber int,
	maxReflections int,
) {
	alternatives := w.EnumerateWinningRoutesUpTo(
		maxReflections,
	)

	intendedMirrors := make(map[world.Position]bool)

	for _, route := range routes {
		for _, mirror := range route.mirrors {
			intendedMirrors[mirror.Position] = true
		}
	}

	fmt.Printf(
		"\nShortcut analysis (maximum %d reflections)\n",
		maxReflections,
	)

	for switchIndex := range w.Switches {
		var best world.WinningRoute

		found := false
		count := 0
		minChanges := len(w.Mirrors) + 1

		for _, alternative := range alternatives {
			if alternative.SwitchIndex != switchIndex {
				continue
			}

			count++

			changes := requiredMirrorChanges(
				w,
				alternative,
			)

			minChanges = min(minChanges, changes)

			if !found ||
				alternative.Reflections < best.Reflections ||
				(alternative.Reflections == best.Reflections &&
					changes < requiredMirrorChanges(w, best)) ||
				(alternative.Reflections == best.Reflections &&
					changes == requiredMirrorChanges(w, best) &&
					len(alternative.Segments) < len(best.Segments)) {

				best = alternative
				found = true
			}
		}

		if !found {
			fmt.Printf(
				"  Switch %d: no solution within %d reflections\n",
				switchIndex+1,
				maxReflections,
			)

			continue
		}

		emitterType := "intended"

		if best.EmitterIndex >= len(routes) {
			emitterType = "decoy"
		}

		decoyMirrors := 0

		for _, setting := range best.Mirrors {
			pos := w.Mirrors[setting.Index].Position

			if !intendedMirrors[pos] {
				decoyMirrors++
			}
		}

		fmt.Printf(
			"  Switch %d: solutions=%d "+
				"minReflections=%d "+
				"minChanges=%d "+
				"shortestLength=%d "+
				"emitter=%d (%s) "+
				"routeChanges=%d "+
				"decoyMirrors=%d\n",
			switchIndex+1,
			count,
			best.Reflections,
			minChanges,
			len(best.Segments),
			best.EmitterIndex+1,
			emitterType,
			requiredMirrorChanges(w, best),
			decoyMirrors,
		)

		if routeNumber != 0 &&
			routeNumber != switchIndex+1 {
			continue
		}

		// Visualize the selected shortcut.
		fmt.Fprint(
			svg,
			`<polyline fill="none"
			 stroke="#ffd447"
			 stroke-width="0.18"
			 stroke-dasharray="0.3 0.18"
			 stroke-linejoin="round"
			 points="`,
		)

		start := best.Segments[0].From

		fmt.Fprintf(
			svg,
			"%.1f,%.1f ",
			float64(start.X)+0.5,
			float64(start.Y)+0.5,
		)

		for _, segment := range best.Segments {
			fmt.Fprintf(
				svg,
				"%.1f,%.1f ",
				float64(segment.To.X)+0.5,
				float64(segment.To.Y)+0.5,
			)
		}

		svg.WriteString(`"/>`)
	}
}
