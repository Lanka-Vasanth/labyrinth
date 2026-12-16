package gameplay

type Phase uint8

const (
	PhasePuzzle Phase = iota
	PhaseKeyRace
	PhaseFinished
)

func (phase Phase) String() string {
	switch phase {
	case PhasePuzzle:
		return "Puzzle"
	case PhaseKeyRace:
		return "Key Race"
	case PhaseFinished:
		return "Finished"
	default:
		return "Unknown"
	}
}
