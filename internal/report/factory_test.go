package report_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/events"
	"github.com/backbone81/bar-replay-analytics/internal/report"
)

var _ = Describe("Factories", func() {
	It("counts a factory idle from when it is finished without orders, or its queue runs or is left empty", func() {
		eventsFile := newTestEventsFile()
		addEvents(eventsFile,
			factoryFinished(0, 300, 3),
			factoryIdle(0, 300),
			factoryCommand(1800, 1),
			factoryIdle(5400, 300),
			factoryCommand(7200, 2),
			// A cancelled queue: the engine sends no UnitIdle.
			factoryCommand(7800, 0),
		)

		result, err := report.NewReport(newTestDemo(), newTestSetupScript(), eventsFile)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Players[1].Factories).To(Equal([]report.Builder{{
			Name:         "Bot Lab 1",
			Time:         report.Interval{Start: 0, End: report.Duration(310 * time.Second)},
			Idle:         report.Duration(170 * time.Second),
			IdleFraction: 0.55,
			// The last idle stretch, 50 s, is shorter than IdleStretchLength.
			IdleStretches: []report.Interval{interval(0, 60), interval(180, 240)},
			Builds:        []report.BuildCount{},
		}}))
	})

	It("never counts a factory on repeat idle", func() {
		eventsFile := newTestEventsFile()
		addEvents(eventsFile, factoryFinished(0, 300, 3), factoryCommand(15, 1))

		result, err := report.NewReport(newTestDemo(), newTestSetupScript(), eventsFile)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Players[1].Factories[0].Idle).To(BeZero())
	})

	It("adds up the factories of each interval by tech level, numbered per name, without construction turrets", func() {
		eventsFile := newTestEventsFile()
		eventsFile.UnitDefs[11] = factoryDef("corlab", "Bot Lab", "1")
		eventsFile.UnitDefs[12] = factoryDef("coralab", "Advanced Bot Lab", "2")
		eventsFile.UnitDefs[13] = factoryDef("corhalab", "Half Lab", "2.5")
		eventsFile.UnitDefs[14] = factoryDef("corgant", "Experimental Gantry", "3")
		eventsFile.UnitDefs[15] = events.UnitDef{
			Name:                "cornanotc",
			TranslatedHumanName: "Construction Turret",
			IsBuilder:           true,
		}
		addEvents(eventsFile,
			factoryFinished(0, 300, 3),
			factoryFinished(0, 301, 11),
			factoryFinished(0, 302, 12),
			factoryFinished(0, 303, 13),
			factoryFinished(0, 304, 14),
			factoryFinished(0, 305, 15),
			factoryIdle(900, 304),
		)

		result, err := report.NewReport(newTestDemo(), newTestSetupScript(), eventsFile)

		Expect(err).NotTo(HaveOccurred())
		Expect(builderNames(result.Players[1].Factories)).To(Equal([]string{
			"Bot Lab 1", "Bot Lab 2", "Advanced Bot Lab 1", "Half Lab 1", "Experimental Gantry 1",
		}))
		Expect(result.Players[1].Economy.Intervals[0].Factories).To(Equal(report.FactoryClasses{
			Tech1: report.BuilderUse{Alive: 2},
			Tech2: report.BuilderUse{Alive: 2},
			Tech3: report.BuilderUse{Alive: 1, Idle: 0.5},
		}))
	})

	It("fails on a factory whose tech level is not a number", func() {
		eventsFile := newTestEventsFile()
		eventsFile.UnitDefs[11] = factoryDef("corlab", "Bot Lab", "x")
		addEvents(eventsFile, factoryFinished(0, 300, 11))

		Expect(report.NewReport(newTestDemo(), newTestSetupScript(), eventsFile)).Error().To(HaveOccurred())
	})
})

// factoryDef returns the unit def of a factory with techLevel.
func factoryDef(name string, humanName string, techLevel string) events.UnitDef {
	return events.UnitDef{
		Name:                name,
		TranslatedHumanName: humanName,
		IsFactory:           true,
		IsBuilder:           true,
		CanMove:             true,
		CustomParams:        map[string]string{"techlevel": techLevel},
	}
}

// factoryFinished returns the event of the unit with unitID and unitDefID of player 1 being finished at frame.
func factoryFinished(frame int, unitID int, unitDefID int) events.Event {
	return events.Event{
		Frame:        frame,
		UnitFinished: &events.UnitFinished{UnitID: unitID, UnitDefID: unitDefID, UnitTeam: 1},
	}
}

// factoryIdle returns the event of the bot lab with unitID of player 1 being idle from frame on.
func factoryIdle(frame int, unitID int) events.Event {
	return events.Event{Frame: frame, UnitIdle: &events.UnitIdle{UnitID: unitID, UnitDefID: 3, UnitTeam: 1}}
}

// factoryCommand returns the event of the bot lab with unit ID 300 of player 1 being given a build command at frame,
// with commandCount commands in its build queue after it.
func factoryCommand(frame int, commandCount int) events.Event {
	return events.Event{Frame: frame, UnitCommand: &events.UnitCommand{
		UnitID:       300,
		UnitDefID:    3,
		UnitTeam:     1,
		CmdID:        -4,
		CommandCount: commandCount,
	}}
}
