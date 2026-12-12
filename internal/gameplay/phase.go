package gameplay

type Phase uint8

const (
	PhasePlaying Phase = iota
	PhaseFinished
)

func (phase Phase) String() string {
	switch phase {
	case PhasePlaying:
		return "Playing"
	case PhaseFinished:
		return "Finished"
	default:
		return "Unknown"
	}
}
