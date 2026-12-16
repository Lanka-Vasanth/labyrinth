package world

type Switch struct {
	Position  Position
	OwnerSlot int
	Active    bool
}

type Exit struct {
	Position Position
	Unlocked bool
}

type KeyLocation uint8

const (
	KeyUnavailable KeyLocation = iota
	KeyGround
	KeyCarried
)

type Key struct {
	Location    KeyLocation
	Position    Position
	CarrierSlot int
}

func (world *World) GroundKeyAt(pos Position) bool {
	return world.Key.Location == KeyGround && world.Key.Position == pos
}

func (world *World) SwitchAt(pos Position) (int, bool) {
	for i := range world.Switches {
		if world.Switches[i].Position == pos {
			return i, true
		}
	}

	return -1, false
}

func (world *World) ActiveSwitchCount() int {
	count := 0

	for _, reciever := range world.Switches {
		if reciever.Active {
			count++
		}
	}

	return count
}

func (world *World) AllSwitchesActive() bool {
	return len(world.Switches) > 0 && world.ActiveSwitchCount() == len(world.Switches)
}
