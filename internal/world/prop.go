package world

type PropKind uint8

const (
	PropBarrel PropKind = iota
	PropCrate
	PropStatue
	PropCarpet
	PropBones
	PropDebris
)

type PropDef struct {
	Kind     PropKind
	Width    int
	Height   int
	Solid    bool
	RoomOnly bool
}

type Prop struct {
	Kind     PropKind
	Position Position
	Rotation uint8
}

var propDefinitions = [...]PropDef{
	{
		Kind:  PropBarrel,
		Width: 1, Height: 1,
		Solid: true, RoomOnly: true,
	},
	{
		Kind:  PropCrate,
		Width: 1, Height: 1,
		Solid: true, RoomOnly: true,
	},
	{
		Kind:  PropStatue,
		Width: 1, Height: 1,
		Solid: true, RoomOnly: true,
	},
	{
		Kind:  PropCarpet,
		Width: 3, Height: 2,
		Solid: false, RoomOnly: true,
	},
	{
		Kind:  PropBones,
		Width: 1, Height: 1,
		Solid: false, RoomOnly: false,
	},
	{
		Kind:  PropDebris,
		Width: 1, Height: 1,
		Solid: false, RoomOnly: false,
	},
}

func (kind PropKind) Definition() PropDef {
	return propDefinitions[kind]
}

func PropKinds() []PropKind {
	kinds := make([]PropKind, 0, len(propDefinitions))

	for _, def := range propDefinitions {
		kinds = append(kinds, def.Kind)
	}

	return kinds
}

func (prop Prop) Definition() PropDef {
	return prop.Kind.Definition()
}

func (prop Prop) Footprint() Room {
	def := prop.Definition()

	width := def.Width
	height := def.Height

	if prop.Rotation%2 != 0 {
		width, height = height, width
	}

	return Room{
		X:      prop.Position.X,
		Y:      prop.Position.Y,
		Width:  width,
		Height: height,
	}
}
