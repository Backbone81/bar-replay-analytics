package events_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/backbone81/bar-replay-analytics/internal/events"
	"github.com/backbone81/bar-replay-analytics/internal/replay/player/widget"
)

var _ = Describe("File", func() {
	Context("Read", func() {
		It("reads the events, the game, the teams, the unit defs and the end", func() {
			Expect(events.Read(strings.NewReader(document(gameOverEnd, unitFinished)))).To(Equal(&events.File{
				Events: []events.Event{
					{Frame: 30, UnitFinished: &events.UnitFinished{UnitID: 2858, UnitDefID: 101, UnitTeam: 0}},
				},
				Game: events.Game{
					MapName:  "Argent Strata 1.1",
					MapSizeX: 8192,
					MapSizeZ: 8192,
					MaxUnits: 32000,
				},
				Teams:    []events.Team{{TeamID: 0, StartUnit: new(101), Name: "Player"}},
				UnitDefs: map[int]events.UnitDef{101: {Name: "corcom"}},
				End:      &events.End{Frame: 1800, Reason: events.EndReasonGameOver},
			}))
		})

		It("reads a file without events", func() {
			file, err := events.Read(strings.NewReader(document(gameOverEnd)))

			Expect(err).NotTo(HaveOccurred())
			Expect(file.Events).To(BeEmpty())
		})

		It("reads a game over without winners, as the widget writes it for BAR before test-28576", func() {
			file, err := events.Read(strings.NewReader(document(gameOverEnd, `{"frame":1800,"gameOver":{}}`)))

			Expect(err).NotTo(HaveOccurred())
			Expect(file.Events).To(HaveExactElements(events.Event{Frame: 1800, GameOver: &events.GameOver{}}))
		})

		It("rejects a file that is not valid JSON", func() {
			Expect(events.Read(strings.NewReader(`{"events":[`))).Error().To(HaveOccurred())
		})

		It("rejects a file with data after the document", func() {
			Expect(events.Read(strings.NewReader(document(gameOverEnd) + "{}"))).Error().To(HaveOccurred())
		})

		It("rejects a file without end", func() {
			Expect(events.Read(strings.NewReader(`{"events":[` + unitFinished + `]}`))).Error().To(HaveOccurred())
		})

		It("rejects a file whose game did not end", func() {
			stalledEnd := `{"frame":1800,"reason":"stalled"}`

			Expect(events.Read(strings.NewReader(document(stalledEnd, unitFinished)))).Error().To(HaveOccurred())
		})

		It("rejects a map without size", func() {
			data := strings.Replace(document(gameOverEnd), `"mapSizeZ":8192`, `"mapSizeZ":0`, 1)

			Expect(events.Read(strings.NewReader(data))).Error().To(HaveOccurred())
		})

		It("rejects an event with two types", func() {
			twoTypes := `{"frame":30,"unitFinished":{"unitDefID":101},"unitGiven":{"unitDefID":101}}`

			Expect(events.Read(strings.NewReader(document(gameOverEnd, twoTypes)))).Error().To(HaveOccurred())
		})

		It("rejects frames that go backwards", func() {
			earlier := `{"frame":29,"unitFinished":{"unitDefID":101}}`

			Expect(events.Read(strings.NewReader(document(gameOverEnd, unitFinished, earlier)))).Error().To(HaveOccurred())
		})

		It("rejects an end before the last event", func() {
			earlyEnd := `{"frame":29,"reason":"gameover"}`

			Expect(events.Read(strings.NewReader(document(earlyEnd, unitFinished)))).Error().To(HaveOccurred())
		})

		It("rejects an event that refers to a unit def not in the unit defs", func() {
			unknownUnitDef := `{"frame":30,"unitFinished":{"unitDefID":999}}`

			Expect(events.Read(strings.NewReader(document(gameOverEnd, unknownUnitDef)))).Error().To(HaveOccurred())
		})

		It("rejects a team whose start unit is not in the unit defs", func() {
			data := strings.Replace(document(gameOverEnd), `"startUnit":101`, `"startUnit":999`, 1)

			Expect(events.Read(strings.NewReader(data))).Error().To(HaveOccurred())
		})

		It("rejects a unit def whose weapon is not in the weapon defs", func() {
			data := strings.Replace(document(gameOverEnd), `{"name":"corcom"}`,
				`{"name":"corcom","weapons":[{"weaponDef":17,"onlyTargets":[]}]}`, 1)

			Expect(events.Read(strings.NewReader(data))).Error().To(HaveOccurred())
		})

		It("accepts a unit def whose weapon is in the weapon defs", func() {
			data := strings.Replace(document(gameOverEnd), `{"name":"corcom"}},`,
				`{"name":"corcom","weapons":[{"weaponDef":17,"onlyTargets":[]}]}},"weaponDefs":{"17":{"name":"x"}},`, 1)

			Expect(events.Read(strings.NewReader(data))).Error().NotTo(HaveOccurred())
		})
	})

	Context("ReadFormatVersion", func() {
		It("reads only the format version and the end", func() {
			data := `{"formatVersion":1,` + strings.TrimPrefix(document(gameOverEnd, unitFinished), "{")

			Expect(events.ReadFormatVersion(strings.NewReader(data))).To(Equal(&events.File{
				FormatVersion: 1,
				End:           &events.End{Frame: 1800, Reason: events.EndReasonGameOver},
			}))
		})

		It("reads a file without format version as format version 0", func() {
			Expect(events.ReadFormatVersion(strings.NewReader(document(gameOverEnd)))).
				To(HaveField("FormatVersion", 0))
		})

		It("does not validate anything but the end", func() {
			data := strings.Replace(document(gameOverEnd), `"mapSizeZ":8192`, `"mapSizeZ":0`, 1)

			Expect(events.ReadFormatVersion(strings.NewReader(data))).Error().NotTo(HaveOccurred())
		})

		It("rejects a file that is not valid JSON", func() {
			Expect(events.ReadFormatVersion(strings.NewReader(`{"formatVersion":1,"events":[`))).
				Error().To(HaveOccurred())
		})

		It("rejects a file with data after the document", func() {
			Expect(events.ReadFormatVersion(strings.NewReader(document(gameOverEnd) + "{}"))).
				Error().To(HaveOccurred())
		})

		It("rejects a file without end", func() {
			Expect(events.ReadFormatVersion(strings.NewReader(`{"formatVersion":1,"events":[]}`))).
				Error().To(HaveOccurred())
		})

		It("rejects a file whose game did not end", func() {
			stalledEnd := `{"frame":1800,"reason":"stalled"}`

			Expect(events.ReadFormatVersion(strings.NewReader(document(stalledEnd)))).Error().To(HaveOccurred())
		})
	})

	Context("ReadFormatVersionFile", func() {
		It("reads the format version and the end of the file", func() {
			Expect(events.ReadFormatVersionFile(filepath.Join("testdata", "events.json"))).To(Equal(&events.File{
				FormatVersion: testdataFile().FormatVersion,
				End:           testdataFile().End,
			}))
		})

		It("returns an error for a missing file", func() {
			Expect(events.ReadFormatVersionFile(filepath.Join("testdata", "missing.json"))).Error().To(HaveOccurred())
		})
	})

	Context("ValidateEventsFile", func() {
		It("fails without an events file", func() {
			eventsFilePath := filepath.Join(GinkgoT().TempDir(), "game_events.json")

			Expect(events.ValidateEventsFile(eventsFilePath)).To(MatchError(os.ErrNotExist))
		})

		DescribeTable("accepts a complete events file of at least the widget's format version",
			func(formatVersion int) {
				eventsFilePath := filepath.Join(GinkgoT().TempDir(), "game_events.json")
				writeFile(eventsFilePath, eventsFileContent(formatVersion, events.EndReasonGameOver))

				Expect(events.ValidateEventsFile(eventsFilePath)).To(Succeed())
			},
			Entry("the same version", widget.FormatVersion),
			Entry("a newer version", widget.FormatVersion+1),
		)

		DescribeTable("rejects an events file that is not complete and current",
			func(eventsFile string) {
				eventsFilePath := filepath.Join(GinkgoT().TempDir(), "game_events.json")
				writeFile(eventsFilePath, eventsFile)

				Expect(events.ValidateEventsFile(eventsFilePath)).ToNot(Succeed())
			},
			Entry("without an end", eventsFileContent(widget.FormatVersion, "")),
			Entry("of a game that did not end", eventsFileContent(widget.FormatVersion, events.EndReasonStalled)),
			Entry("cut off", eventsFileContent(widget.FormatVersion, events.EndReasonGameOver)[:10]),
			Entry("of an older format version", eventsFileContent(widget.FormatVersion-1, events.EndReasonGameOver)),
		)
	})

	Context("ReadFile", func() {
		It("reads every event type, skips unknown ones and ignores unknown fields", func() {
			Expect(events.ReadFile(filepath.Join("testdata", "events.json"))).To(Equal(testdataFile()))
		})

		It("returns an error for a missing file", func() {
			Expect(events.ReadFile(filepath.Join("testdata", "missing.json"))).Error().To(HaveOccurred())
		})
	})
})

// gameOverEnd is the end of a file whose game ended.
const gameOverEnd = `{"frame":1800,"reason":"gameover"}`

// unitFinished is an event as the widget writes it.
const unitFinished = `{"frame":30,"unitFinished":{"unitID":2858,"unitDefID":101,"unitTeam":0}}`

// document returns an events file with end and the events, as the widget writes it, with one team and one unit def.
func document(end string, events ...string) string {
	return "{\"events\":[\n" + strings.Join(events, ",\n") + "\n]," +
		`"game":{"mapName":"Argent Strata 1.1","mapSizeX":8192,"mapSizeZ":8192,"maxUnits":32000},` +
		`"teams":[{"teamID":0,"startUnit":101,"name":"Player"}],` +
		`"unitDefs":{"101":{"name":"corcom"}},` +
		`"end":` + end + "}\n"
}

// testdataFile returns the content of testdata/events.json.
func testdataFile() *events.File {
	return &events.File{
		FormatVersion: 1,
		Events: []events.Event{
			{Frame: 0, UnitCreated: &events.UnitCreated{UnitID: 2858, UnitDefID: 101, UnitTeam: 0, X: 1698, Z: 6452}},
			{Frame: 0, UnitFinished: &events.UnitFinished{UnitID: 2858, UnitDefID: 101, UnitTeam: 0}},
			{Frame: 0, UnitIdle: &events.UnitIdle{UnitID: 2858, UnitDefID: 101, UnitTeam: 0}},
			{Frame: 1, TeamResources: &events.TeamResources{
				TeamID:        0,
				MetalCurrent:  1000,
				MetalStorage:  1000,
				EnergyCurrent: 999.5,
				EnergyStorage: 1000,
			}},
			{Frame: 15, UnitCommand: &events.UnitCommand{
				UnitID:       2858,
				UnitDefID:    101,
				UnitTeam:     0,
				CmdID:        -102,
				CmdParams:    []float64{1800, 120.5, 6400, 0},
				CmdOpts:      32,
				CommandCount: 1,
			}},
			{Frame: 30, UnitCreated: &events.UnitCreated{
				UnitID:    1604,
				UnitDefID: 102,
				UnitTeam:  0,
				X:         1800,
				Z:         6400,
				BuilderID: new(2858),
			}},
			{Frame: 900, UnitCmdDone: &events.UnitCmdDone{
				UnitID:    2858,
				UnitDefID: 101,
				UnitTeam:  0,
				CmdID:     -102,
				CmdParams: []float64{1800, 120.5, 6400, 0},
				CmdOpts:   32,
				CmdTag:    7,
			}},
			{Frame: 1200},
			{Frame: 1500, UnitGiven: &events.UnitGiven{UnitID: 1604, UnitDefID: 102, NewTeam: 1, OldTeam: 0}},
			{Frame: 1800, UnitDestroyed: &events.UnitDestroyed{
				UnitID:        2858,
				UnitDefID:     101,
				UnitTeam:      0,
				X:             1700,
				Z:             6450,
				BuildProgress: 1,
				AttackerID:    new(4711),
				AttackerDefID: new(101),
				AttackerTeam:  new(1),
				WeaponDefID:   17,
			}},
			{Frame: 1800, TeamDied: &events.TeamDied{TeamID: 0}},
			{Frame: 1800, GameOver: &events.GameOver{WinningAllyTeams: []int{1}}},
		},
		Game: events.Game{
			MapName:     "Argent Strata 1.1",
			MapSizeX:    8192,
			MapSizeZ:    8192,
			GameName:    "Beyond All Reason",
			GameVersion: "test-31720-0f97aa5",
			MaxUnits:    32000,
			MetalSpots:  []events.Position{{X: 1720, Z: 6440}, {X: 6520, Z: 1784}},
			GeoSpots:    []events.Position{{X: 4096, Z: 4096}},
		},
		Sides: []events.Side{
			{SideName: "armada", CaseName: "Armada", StartUnit: "armcom"},
			{SideName: "cortex", CaseName: "Cortex", StartUnit: "corcom"},
			{SideName: "random", CaseName: "Random", StartUnit: "dummycom"},
			{SideName: "legion", CaseName: "Legion", StartUnit: "legcom"},
		},
		Teams: []events.Team{
			{
				TeamID:           0,
				Leader:           0,
				IsDead:           false,
				HasAI:            false,
				Side:             "cortex",
				AllyTeam:         0,
				IncomeMultiplier: 1,
				CustomTeamKeys:   map[string]string{},
				StartUnit:        new(101),
				Name:             "Player",
			},
			{
				TeamID:           1,
				Leader:           0,
				IsDead:           true,
				HasAI:            true,
				Side:             "random",
				AllyTeam:         1,
				IncomeMultiplier: 1.5,
				CustomTeamKeys:   map[string]string{"startpos": "1"},
				StartUnit:        new(101),
				Name:             "BARbarianAI(1) (UNKNOWN)",
			},
		},
		TeamStats: map[int][]events.TeamStats{
			0: {
				{},
				{
					Time:             60,
					Frame:            1800,
					MetalUsed:        1100.5,
					MetalProduced:    1200.25,
					MetalExcess:      1,
					MetalReceived:    2,
					MetalSent:        3,
					EnergyUsed:       9000,
					EnergyProduced:   9500,
					EnergyExcess:     4,
					EnergyReceived:   5,
					EnergySent:       6,
					DamageDealt:      700,
					DamageReceived:   800,
					UnitsProduced:    2,
					UnitsDied:        1,
					UnitsReceived:    7,
					UnitsSent:        1,
					UnitsCaptured:    8,
					UnitsOutCaptured: 9,
					UnitsKilled:      10,
				},
			},
		},
		UnitDefs: map[int]events.UnitDef{
			101: {
				Name:                "corcom",
				TranslatedHumanName: "Cortex Commander",
				MetalCost:           2700,
				EnergyCost:          26000,
				BuildTime:           75000,
				IsBuilder:           true,
				CanMove:             true,
				BuildSpeed:          300,
				BuildDistance:       145,
				EnergyMake:          30,
				MaxWeaponRange:      300,
				MetalStorage:        500,
				EnergyStorage:       500,
				SightDistance:       450,
				AirSightDistance:    585,
				RadarDistance:       700,
				SonarDistance:       450,
				Speed:               37.5,
				Health:              3700,
				Weapons: []events.UnitWeapon{
					{WeaponDef: 17, OnlyTargets: []string{"notsub"}},
					{WeaponDef: 17, OnlyTargets: []string{}},
				},
				CustomParams: map[string]string{"techlevel": "1", "unitgroup": "builder", "iscommander": "1"},
			},
			102: {
				Name:                "corlab",
				TranslatedHumanName: "Bot Lab",
				MetalCost:           600,
				EnergyCost:          1300,
				BuildTime:           6500,
				IsFactory:           true,
				IsBuilder:           true,
				CanMove:             true,
				BuildSpeed:          150,
				BuildDistance:       128,
				Weapons:             []events.UnitWeapon{},
				CustomParams:        map[string]string{},
			},
		},
		WeaponDefs: map[int]events.WeaponDef{
			17: {Name: "corcomlaser", DamageAreaOfEffect: 6, ExplosionSpeed: 3, Range: 300},
		},
		End: &events.End{Frame: 1800, Reason: events.EndReasonGameOver},
	}
}
