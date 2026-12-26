package world

type PropKind uint8

const (
	PropBarrel PropKind = iota
	PropCrate1
	PropCrate2
	PropBox1
	PropComputer1
	PropCryonic
	PropShelf1
	PropShelf2
	PropLabcoat1
	PropLabcoat2
	PropFluid1
	PropFluid2
	PropPapers1
	PropPapers2
)

type PropDef struct {
	Kind             PropKind
	Width            int
	Height           int
	Solid            bool
	RoomOnly         bool
	VisualScale      float64
	FixedOrientation bool
}

type Prop struct {
	Kind        PropKind
	Position    Position
	Rotation    uint8
	VisualScale float64
}

var propDefinitions = [...]PropDef{
	{
		Kind:  PropBarrel,
		Width: 1, Height: 1,
		Solid: true, RoomOnly: true, FixedOrientation: true,
	},
	{
		Kind:  PropCrate1,
		Width: 1, Height: 1,
		Solid: true, RoomOnly: true, FixedOrientation: true,
	},
	{
		Kind:  PropCrate2,
		Width: 2, Height: 1,
		Solid: true, RoomOnly: true, FixedOrientation: true,
	},
	{
		Kind:  PropBox1,
		Width: 1, Height: 1,
		Solid: true, RoomOnly: true, FixedOrientation: true,
	},
	{
		Kind:  PropComputer1,
		Width: 1, Height: 1,
		Solid: true, RoomOnly: true, FixedOrientation: true,
	},
	{
		Kind:  PropCryonic,
		Width: 1, Height: 2,
		Solid: true, RoomOnly: true, FixedOrientation: true,
	},
	{
		Kind:  PropShelf1,
		Width: 1, Height: 2,
		Solid: true, RoomOnly: true, FixedOrientation: true,
	},
	{
		Kind:  PropShelf2,
		Width: 2, Height: 2,
		Solid: true, RoomOnly: true,
	},
	{
		Kind:  PropLabcoat1,
		Width: 1, Height: 1,
		Solid: false, RoomOnly: false,
	},
	{
		Kind:  PropLabcoat2,
		Width: 1, Height: 1,
		Solid: false, RoomOnly: false,
	},
	{
		Kind:  PropFluid1,
		Width: 1, Height: 1,
		Solid: false, RoomOnly: false,
	},
	{
		Kind:  PropFluid2,
		Width: 2, Height: 2,
		Solid: false, RoomOnly: false,
	},
	{
		Kind:  PropPapers1,
		Width: 2, Height: 2,
		Solid: false, RoomOnly: true,
	},
	{
		Kind:  PropPapers2,
		Width: 1, Height: 1,
		Solid: false, RoomOnly: true,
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

func (prop Prop) RenderScale() float64 {
	if prop.VisualScale != 0 {
		return prop.VisualScale
	}

	if scale := prop.Definition().VisualScale; scale != 0 {
		return scale
	}

	return 1.0
}
