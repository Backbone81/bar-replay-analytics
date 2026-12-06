package report

import "github.com/backbone81/bar-replay-analytics/internal/events"

// The classes of factories, by which FactoryClasses adds up their use. Per factory, its name tells it.
const (
	// factoryClassTech1 is a factory of tech level below 2, like the Bot Lab.
	factoryClassTech1 = "tech1"

	// factoryClassTech2 is a factory of tech level 2 to below 3, like the Advanced Bot Lab.
	factoryClassTech2 = "tech2"

	// factoryClassTech3 is a factory of tech level 3 or more, the experimental gantries.
	factoryClassTech3 = "tech3"
)

// FactoryClasses provides how the factories of a player were used in an interval, by tech level. Construction turrets
// are no factories.
type FactoryClasses struct {
	// Tech1 provides the use of the tech 1 factories.
	Tech1 BuilderUse `json:"tech1"`

	// Tech2 provides the use of the tech 2 factories.
	Tech2 BuilderUse `json:"tech2"`

	// Tech3 provides the use of the tech 3 factories, the experimental gantries.
	Tech3 BuilderUse `json:"tech3"`
}

// factoryClassOf returns the class of a unit def and true if it is a factory (events.UnitDef.IsFactory), else false.
// Returns an error if the tech level of a factory is not a number.
func factoryClassOf(unitDef events.UnitDef) (string, bool, error) {
	if !unitDef.IsFactory {
		return "", false, nil
	}
	level, err := techLevel(unitDef)
	if err != nil {
		return "", false, err
	}
	switch {
	case level >= 3:
		return factoryClassTech3, true, nil
	case level >= 2:
		return factoryClassTech2, true, nil
	}
	return factoryClassTech1, true, nil
}

// factoryClasses returns the use of the factories in span, see FactoryClasses.
func (a builderActivity) factoryClasses(span frameSpan) FactoryClasses {
	use := a.use(span)
	return FactoryClasses{
		Tech1: use[factoryClassTech1],
		Tech2: use[factoryClassTech2],
		Tech3: use[factoryClassTech3],
	}
}
