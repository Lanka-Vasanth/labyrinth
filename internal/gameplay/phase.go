package gameplay

type Phase uint8

const (
	PhaseExploration Phase = iota
	PhaseEscape
	PhaseFinished
)

func (phase Phase) String() string {
	switch phase {
	case PhaseExploration:
		return "Exploration"
	case PhaseEscape:
		return "Escape"
	case PhaseFinished:
		return "Finished"
	default:
		return "Unknown"
	}
}
