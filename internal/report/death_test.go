package report_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/events"
	"github.com/backbone81/bar-replay-analytics/internal/report"
)

var _ = Describe("Deaths", func() {
	It("gives kills where the victim died, and losses where the unit died", func() {
		eventsFile := newDeathsEventsFile(1500)
		result, err := newIntervalReport(eventsFile)
		Expect(err).NotTo(HaveOccurred())

		Expect(report.Deaths(eventsFile, result.Players, 0, report.Window{}, 4500)).To(Equal([]report.Death{
			{PlayerID: 0, IsKill: true, Frame: 1000, Metal: 50, X: 6600, Z: 1800},
			{PlayerID: 0, Frame: 1500, Metal: 110, X: 1500, Z: 3000},
			{PlayerID: 0, Frame: 3000, Metal: 50},
		}))
	})

	It("counts a death at To but not at From, frame 0 from 0, and every later one to the end", func() {
		eventsFile := newDeathsEventsFile(0, 900, 1800, 6000)
		result, err := newIntervalReport(eventsFile)
		Expect(err).NotTo(HaveOccurred())
		players := result.Players

		Expect(lossFrames(eventsFile, players, report.Window{To: seconds(30)})).To(Equal([]int{0, 900}))
		Expect(lossFrames(eventsFile, players, report.Window{From: seconds(30), To: seconds(60)})).To(Equal([]int{1800}))
		Expect(lossFrames(eventsFile, players, report.Window{From: seconds(60)})).To(Equal([]int{3000, 6000}))
		Expect(lossFrames(eventsFile, players, report.Window{From: seconds(100), To: seconds(150)})).
			To(Equal([]int{6000}))
	})

	It("puts the losses of each interval into the cells and metal of the report's loss locations", func() {
		eventsFile := newDeathsEventsFile(0, 450, 900, 1300, 2000, 2700, 3600, 4400)
		result, err := newIntervalReport(eventsFile)
		Expect(err).NotTo(HaveOccurred())

		for _, interval := range result.Players[0].LossLocations {
			window := report.Window{From: interval.Time.Start, To: interval.Time.End}
			metal := map[string]float64{}
			for _, death := range report.Deaths(eventsFile, result.Players, 0, window, 4500) {
				if !death.IsKill {
					metal[result.MapGrid.Cell(death.X, death.Z)] += death.Metal
				}
			}
			want := map[string]float64{}
			for _, cell := range interval.Cells {
				want[cell.Cell] = cell.Units.Metal + cell.Buildings.Metal
			}
			Expect(metal).To(Equal(want), interval.Time.String())
		}
	})
})

// seconds returns s seconds of game time.
func seconds(s int) report.Duration {
	return report.Duration(time.Duration(s) * time.Second)
}

// newDeathsEventsFile returns the test events file with a construction bot of player 0 at each frame, killed by
// player 1 at x = frame, z = 2 * frame, and a metal extractor of player 1 killed by player 0 at frame 1000. The
// metal extractor of player 0 dies at frame 3000 at 0, 0.
func newDeathsEventsFile(frames ...int) *events.File {
	eventsFile := newTestEventsFile()
	killedMetalExtractor := unitKilled(1000, 201, 6, 1, 0)
	killedMetalExtractor.UnitDestroyed.X = 6600
	killedMetalExtractor.UnitDestroyed.Z = 1800
	addEvents(eventsFile, killedMetalExtractor)
	for i, frame := range frames {
		killed := unitKilled(frame, 300+i, 4, 0, 1)
		killed.UnitDestroyed.X = frame
		killed.UnitDestroyed.Z = 2 * frame
		addEvents(eventsFile, unitCreated(0, 300+i, 4, 102), unitFinished(0, 300+i, 4), killed)
	}
	return eventsFile
}

// lossFrames returns the frames of the losses of player 0 of eventsFile in window, in a game which ended at frame 4500.
func lossFrames(eventsFile *events.File, players []report.Player, window report.Window) []int {
	var frames []int
	for _, death := range report.Deaths(eventsFile, players, 0, window, 4500) {
		if !death.IsKill {
			frames = append(frames, death.Frame)
		}
	}
	return frames
}
