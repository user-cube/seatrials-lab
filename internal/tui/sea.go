package tui

import (
	"math"
	"strings"

	"charm.land/lipgloss/v2"
)

// One wave, in blocks that every terminal font has.
var wave = []rune("▁▂▃▂")

// water draws waves. The shift moves them to the right.
func water(width, shift int) string {
	line := make([]rune, max(0, width))
	for i := range line {
		line[i] = wave[((i-shift)%len(wave)+len(wave))%len(wave)]
	}
	return string(line)
}

// seaLine is the line under the header of a screen: the waves of the website,
// in the colour of the exam. They do not move, because there is text to read.
// A small terminal gets a plain line.
func seaLine(width, height int, colour lipgloss.Style) string {
	if brandSpace(width, height) == 0 {
		return faint.Render(strings.Repeat("─", max(0, width)))
	}
	return colour.Render(water(width, 0))
}

// seaGap is the number of empty lines between the waves and the text. A short
// terminal keeps that line for the text.
func seaGap(width, height int) int {
	if brandSpace(width, height) == 0 || height < 20 {
		return 0
	}
	return 1
}

// swell translates one quiet pattern. Individual cells no longer pulse through
// different heights on every frame while the ship is waiting.
func swell(width, frame int) string {
	levels := []rune("▁▁▂▂▃▂▂▁▁▁▁▁")
	line := make([]rune, max(0, width))
	for i := range line {
		line[i] = levels[((i+frame/3)%len(levels)+len(levels))%len(levels)]
	}
	return string(line)
}

const (
	containerWidth      = 3
	maxVisualContainers = 12
	maxCargoColumns     = 6
	// deckStart is the first column with containers, after the tower.
	deckStart = 5
	// shipRows is the height of the hull, the keel and the water.
	shipRows = 3
	// craneRows is the height of the crane over the containers of the ship.
	craneRows = 3
	// leastTrip is the shortest sea between the ship and the port.
	leastTrip  = 8
	quayMargin = 4 // working space beside the container stack
	quayRise   = 1 // quay deck sits one row above the ship's deck

	// textColour is the colour of the text, which changes with the theme.
	textColour  = "text"
	craneColour = "#d6a34c"
	// trolleyColour is a dark mark on the crane.
	trolleyColour = "#4a3512"
	quayColour    = "#6b7682"
)

// cargo is a number of containers in columns. They have the same shape on the
// ship and on land.
type cargo struct{ count, columns, rows int }

// load puts containers in at most some rows, on a ship that fits in the width
// together with its port. If there are too many, each one stands for a few.
func load(count, rows, width int, port bool) cargo {
	count = min(maxVisualContainers, max(1, count))
	rows = min(2, max(1, rows))
	most := (width - deckStart - 2 - leastTrip - 2) / containerWidth
	if port {
		most = (width - deckStart - 2 - leastTrip - quayMargin - 1) / (2 * containerWidth)
	}
	// Few containers make a low ship, and not one with a single column.
	columns := min(maxCargoColumns, max(1, most), max(3, (count+rows-1)/rows))
	count = min(count, columns*rows)
	return cargo{count, columns, (count + columns - 1) / columns}
}

func (c cargo) ship() int { return deckStart + c.columns*containerWidth + 2 }
func (c cargo) quay() int { return c.columns*containerWidth + quayMargin }

// trip is how many columns the ship sails to the port, or to a flag.
func (c cargo) trip(width int, port bool) int {
	if port {
		return width - c.quay() - 1 - c.ship()
	}
	return width - 2 - c.ship()
}

// colour gives the colours of the mark, without equal ones side by side.
func (c cargo) colour(i int) string {
	if c.columns%3 == 0 {
		i = i%c.columns + i/c.columns
	}
	return []string{"#14b89c", "#ff5a4f", "#ffbd2e"}[i%3]
}

// onShip is the place of a container, from the left of the ship and from the
// top row. The first ones are at the bottom.
func (c cargo) onShip(i int) (x, y float64) {
	return float64(deckStart + i%c.columns*containerWidth), float64(c.rows - 1 - i/c.columns)
}

// onLand is the place of the container that the crane takes after some others,
// from the left of the port.
func (c cargo) onLand(before int) (x, y float64) {
	return float64(1 + (c.columns-1-before%c.columns)*containerWidth), float64(c.rows - 1 - before/c.columns)
}

// canvas uses terminal cells, not simulated pixels. Moving artwork is snapped
// once to this grid so its shape and colours stay identical between positions.
type canvas struct {
	width, height int // in cells
	points        []string
}

func newCanvas(width, height int) *canvas {
	return &canvas{width, height, make([]string, width*height)}
}

// box fills a rectangle with a fixed cell size, including during movement.
func (c *canvas) box(x, y, width, height float64, colour string) {
	left, top := int(math.Round(x)), int(math.Round(y))
	w, h := int(math.Round(width)), int(math.Round(height))
	for j := max(0, top); j < min(c.height, top+h); j++ {
		for i := max(0, left); i < min(c.width, left+w); i++ {
			c.points[j*c.width+i] = colour
		}
	}
}

// cell draws a solid piece; there are no fractional edge glyphs to shimmer.
func (c *canvas) cell(x, y int) string {
	return block(c.points[y*c.width+x])
}

// block draws a full cell, or an empty one without a colour.
func block(colour string) string {
	switch colour {
	case "":
		return " "
	case textColour:
		return "█"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(colour)).Render("█")
}

// cells returns the drawing, one string for each cell.
func (c *canvas) cells() [][]string {
	rows := make([][]string, c.height)
	for y := range rows {
		for x := range c.width {
			rows[y] = append(rows[y], c.cell(x, y))
		}
	}
	return rows
}

// hull draws the ship of the website without its containers: the tower at the
// back, and the hull with its keel.
func (c *canvas) hull(x, y float64, load cargo) {
	rows, width := float64(load.rows), float64(load.ship())
	// Only whole-cell features: the bridge and broad window remain a rigid
	// silhouette rather than changing shape while crossing cell boundaries.
	// It has the colour of the text, to be clear in light and dark themes.
	c.box(x+1, y, 3, rows, textColour)
	c.box(x+2, y, 2, 1, "#297dab")
	c.box(x, y+rows, width, 1, "#28669a")
	c.box(x+1, y+rows+1, width-2, 1, "#c84f48")
}

// A container is one flat-colour unit, consistent with the website's mark.
func (c *canvas) container(x, y float64, load cargo, i int) {
	c.box(math.Round(x), math.Round(y), containerWidth, 1, load.colour(i))
}

// sail draws the ship on its way to the flag. The fraction is the part of the
// trip that is done, and the water behind the ship has the colour.
func sail(load cargo, fraction float64, width, frame int, colour lipgloss.Style) []string {
	fraction = min(1, max(0, fraction))
	at := math.Round(fraction * float64(load.trip(width, false)))
	c := newCanvas(width-2, load.rows+shipRows-1) // the flag, with a space
	c.hull(at, 0, load)
	for i := range load.count {
		x, y := load.onShip(i)
		c.container(at+x, y, load, i)
	}
	var rows []string
	for i, cells := range c.cells() {
		flag := "  "
		if i == c.height-1 {
			flag = " " + yellow.Render("⚑")
		}
		rows = append(rows, strings.Join(cells, "")+flag)
	}
	return append(rows, sea(at+float64(load.ship()), width, fraction == 1, frame, colour))
}

// sea draws the water, with the colour up to the front of the ship.
func sea(front float64, width int, arrived bool, frame int, colour lipgloss.Style) string {
	water, done := []rune(swell(width, frame)), int(math.Round(front))
	if arrived {
		done = width
	}
	return colour.Render(string(water[:done])) + faint.Render(string(water[done:]))
}

// dock draws the ship on its way to a port, where a crane takes the containers
// to land. The number of containers on land is not whole while one moves.
func dock(load cargo, fraction, landed float64, width, frame int, colour lipgloss.Style) []string {
	return dockReturning(load, fraction, landed, width, frame, colour, 0)
}

// returning is the empty-hook journey after an integer number of deliveries.
// It advances independently of readiness counts, so the crane never parks on
// the quay waiting for the next container to become ready.
func dockReturning(load cargo, fraction, landed float64, width, frame int, colour lipgloss.Style, returning float64) []string {
	fraction = min(1, max(0, fraction))
	quay := width - load.quay()
	at := math.Round(fraction * float64(load.trip(width, true)))
	height := craneRows + load.rows + shipRows
	c := newCanvas(width, height)
	c.hull(at, craneRows, load)
	c.box(float64(quay), float64(craneRows+load.rows-quayRise), float64(load.quay()), shipRows+quayRise, quayColour)
	c.box(float64(quay), 1, 1, float64(craneRows+load.rows-quayRise-1), craneColour)
	boom := float64(quay - 1 - load.ship() + deckStart)
	c.box(boom, 0, float64(width)-boom, 1, craneColour)
	// The darker counterweight makes the horizontal boom and its support
	// read as a crane, rather than a line floating above the cargo.
	c.box(float64(width)-2, 0, 2, 1, "#9c773b")

	rope, hook := -1, 0.0
	for i := range load.count {
		before := load.count - 1 - i // the crane starts with the last one
		x, y := load.onShip(i)
		landX, landY := load.onLand(before)
		x, y, landX, landY = x+at, y+craneRows, landX+float64(quay), landY+craneRows-quayRise
		// Up to the crane, across, and down.
		switch part := landed - float64(before); {
		case part >= 1:
			x, y = landX, landY
		case part > 0:
			up, across, down := ease(part/0.25), ease((part-0.25)/0.5), ease((part-0.75)/0.25)
			y += (1 - y) * up
			x += (landX - x) * across
			y += (landY - y) * down
			rope, hook = int(math.Round(x))+containerWidth/2, math.Round(y)
		}
		c.container(x, y, load, i)
	}
	if returning > 0 && landed >= 1 {
		before := min(load.count, int(landed)) - 1
		landX, landY := load.onLand(before)
		next := max(0, load.count-1-int(landed))
		shipX, shipY := load.onShip(next)
		landX, landY = landX+float64(quay), landY+craneRows-quayRise
		shipX, shipY = shipX+at, shipY+craneRows
		x := landX + (shipX-landX)*ease((returning-0.3)/0.5)
		y := landY + (1-landY)*ease(returning/0.3)
		y += (shipY - 1) * ease((returning-0.8)/0.2)
		rope, hook = int(math.Round(x))+containerWidth/2, math.Round(y)
	}
	cells := c.cells()
	for y := 1; rope >= 0 && y < int(hook); y++ {
		cells[y][rope] = lipgloss.NewStyle().Foreground(lipgloss.Color(craneColour)).Render("│")
	}
	if rope >= 0 && rope < width {
		// The trolley is a mark on the boom, which stays in one piece.
		trolley := lipgloss.NewStyle().Foreground(lipgloss.Color(trolleyColour)).Bold(true)
		if boom := c.points[rope]; boom != "" {
			trolley = trolley.Background(lipgloss.Color(boom))
		}
		cells[0][rope] = trolley.Render("╤")
		if returning > 0 && int(hook) < height {
			cells[max(1, int(hook)-1)][rope] = lipgloss.NewStyle().Foreground(lipgloss.Color(craneColour)).Render("┘")
		}
	}
	rows := make([]string, height)
	for y := range rows {
		rows[y] = strings.Join(cells[y], "")
	}
	rows[height-1] = sea(at+float64(load.ship()), quay, fraction == 1, frame, colour) + strings.Join(cells[height-1][quay:], "")
	return rows
}

// Ease crane movement at pickup, each corner and release. Progress and the
// number of delivered containers remain unchanged.
func ease(t float64) float64 { t = min(1, max(0, t)); return t * t * (3 - 2*t) }

// craneSpeed is the largest part of a move that the crane does in a frame.
const craneSpeed = 0.15

// unload moves the crane a little in each frame, up to a number of containers.
// It works faster when many of them wait.
func unload(landed float64, target int) float64 {
	left := float64(target) - landed
	if left <= 0 {
		return landed
	}
	return min(float64(target), landed+min(craneSpeed, 0.03*max(1, left)))
}

// glide moves the ship a little closer to its place in each frame, and slower
// when it arrives. The trip is in columns, so the speed is the same in a small
// and in a big terminal. The progress can jump when a step ends, but the ship
// does not.
func glide(shown, target float64, trip int) float64 {
	columns := float64(max(1, trip))
	left := (target - shown) * columns
	if left < 0.05 {
		return max(shown, target)
	}
	return shown + min(0.45, 0.02+left*0.04)/columns
}
