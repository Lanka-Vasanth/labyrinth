package gameplay

type Phase uint8

const (
	PhasePuzzle Phase = iota
	PhaseKeyRace
	PhaseFinished
	PhaseKeyReveal
)

func (phase Phase) String() string {
	switch phase {
	case PhasePuzzle:
		return "Puzzle"
	case PhaseKeyRace:
		return "Key Race"
	case PhaseFinished:
		return "Finished"
	case PhaseKeyReveal:
		return "Key Reveal"
	default:
		return "Unknown"
	}
}

func (phase Phase) Playable() bool {
	return phase == PhasePuzzle || phase == PhaseKeyRace
}
