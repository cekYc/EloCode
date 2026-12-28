package models

// --- Elo Rank Tiers ---
// Six tiers, each progressively harder to reach (the Elo gap to the next tier
// widens as you climb). Every tier except Legend is split into three divisions
// (III lowest → I highest).
type RankTier string

const (
	RankBeginner    RankTier = "Beginner"
	RankCurious     RankTier = "Curious"
	RankParticipant RankTier = "Participant"
	RankDeveloper   RankTier = "Developer"
	RankSenior      RankTier = "Senior"
	RankLegend      RankTier = "Legend"
)

// tierBand is the [Lo, Hi) Elo span of a tier used for division math.
// Legend is open-ended (Hi == 0) and has no divisions.
type tierBand struct {
	Tier RankTier
	Lo   int
	Hi   int
}

// rankBands, ordered low → high. Gaps widen: 300, 400, 500, 600.
var rankBands = []tierBand{
	{RankBeginner, 500, 1000},
	{RankCurious, 1000, 1300},
	{RankParticipant, 1300, 1700},
	{RankDeveloper, 1700, 2200},
	{RankSenior, 2200, 2800},
	{RankLegend, 2800, 0},
}

var divisionRoman = map[int]string{1: "I", 2: "II", 3: "III"}

// RankFor returns the tier and division for an Elo. Division is 1 (I, highest)
// to 3 (III, lowest); it is 0 for Legend, which has no divisions.
func RankFor(elo int) (RankTier, int) {
	for _, b := range rankBands {
		if b.Tier == RankLegend {
			break
		}
		if elo < b.Hi {
			span := b.Hi - b.Lo
			third := span / 3
			pos := elo - b.Lo // may be negative below the band → clamps to III
			switch {
			case pos >= 2*third:
				return b.Tier, 1
			case pos >= third:
				return b.Tier, 2
			default:
				return b.Tier, 3
			}
		}
	}
	return RankLegend, 0
}

// GetRankTier returns just the tier for an Elo.
func GetRankTier(elo int) RankTier {
	t, _ := RankFor(elo)
	return t
}

// GetRankDivision returns just the division (0 for Legend).
func GetRankDivision(elo int) int {
	_, d := RankFor(elo)
	return d
}

// RankLabel returns a display label such as "Curious II" or "Legend".
func RankLabel(elo int) string {
	t, d := RankFor(elo)
	if d == 0 {
		return string(t)
	}
	return string(t) + " " + divisionRoman[d]
}
