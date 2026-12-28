package matchmaker

import "testing"

func TestHarderQuestionsAreWorthMore(t *testing.T) {
	previous := 0
	for _, difficulty := range []string{"easy", "medium", "hard", "expert"} {
		delta := CalculateEloChange(1200, DifficultyToElo(difficulty), 1, 50)
		if delta <= previous {
			t.Fatalf("%s is worth %d, the level below %d", difficulty, delta, previous)
		}
		previous = delta
	}
}

func TestEloChangeIsLimited(t *testing.T) {
	if d := CalculateEloChange(100, 2200, 1, 0); d != 60 {
		t.Errorf("largest gain is %d, want 60", d)
	}
	if d := CalculateEloChange(3000, 1000, 0, 0); d < -40 || d >= 0 {
		t.Errorf("loss is %d, want between -40 and -1", d)
	}
}

func TestSeasonResetPullsTowardsTheBaseline(t *testing.T) {
	for elo, want := range map[int]int{1200: 1200, 2000: 1800, 800: 900} {
		if got := CalibrateSeasonElo(elo); got != want {
			t.Errorf("CalibrateSeasonElo(%d) = %d, want %d", elo, got, want)
		}
	}
}
