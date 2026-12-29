package world

type BatteryLocation uint8

const (
	BatteryGround BatteryLocation = iota
	BatteryCarried
	BatteryInserted
)

type Battery struct {
	OwnerSlot int
	Location  BatteryLocation
	Position  Position

	ReplacementCount   uint64 `json:",omitempty"`
	LastReplacedBySlot int    `json:",omitempty"`
}

func (world *World) BatteryForSlot(slot int) *Battery {
	for i := range world.Batteries {
		if world.Batteries[i].OwnerSlot == slot {
			return &world.Batteries[i]
		}
	}

	return nil
}

func (world *World) GroundBatteryAt(pos Position) *Battery {
	for i := range world.Batteries {
		battery := &world.Batteries[i]

		if battery.Location == BatteryGround &&
			battery.Position == pos {
			return battery
		}
	}

	return nil
}

func (world *World) InsertedBatteryAt(pos Position) *Battery {
	for i := range world.Batteries {
		battery := &world.Batteries[i]

		if battery.Location == BatteryInserted &&
			battery.Position == pos {
			return battery
		}
	}

	return nil
}
