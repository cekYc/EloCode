package matchmaker

import (
	"math"
)

// Elo rating calculation engine using Glicko-2 simplified variant
// Adapted for code review context: question difficulty affects K-factor

const (
	BaseKFactor = 32.0
	MinKFactor  = 10.0
	MaxKFactor  = 64.0
	// DefaultElo is the baseline rating for a new account / unrated language.
	// Set so new users start in the Beginner tier and climb.
	DefaultElo = 800
	MinElo     = 100
	MaxElo     = 3500
)

// CalculateEloChange computes the Elo delta for a solver
// Parameters:
//   - solverElo: current Elo of the person solving
//   - questionDifficulty: estimated difficulty Elo of the question
//   - outcome: 1.0 = accepted, 0.5 = helpful but not accepted, 0.0 = rejected
//   - solverGamesPlayed: total solutions submitted (affects K-factor for newcomers)
func CalculateEloChange(solverElo, questionDifficulty int, outcome float64, solverGamesPlayed int) int {
	expected := expectedScore(float64(solverElo), float64(questionDifficulty))
	k := dynamicKFactor(solverElo, solverGamesPlayed)

	delta := k * (outcome - expected)

	// Bonus for solving very hard problems relative to your rating
	if outcome >= 0.5 {
		ratingDiff := float64(questionDifficulty - solverElo)
		if ratingDiff > 200 {
			bonus := math.Min(ratingDiff/100.0, 5.0)
			delta += bonus
		}
	}

	// Clamp to prevent extreme swings
	result := int(math.Round(delta))
	if result > 60 {
		result = 60
	}
	if result < -40 {
		result = -40
	}

	return result
}

// CalculateAskerEloChange computes Elo change for the question asker
// Getting your question solved well = slight Elo gain (community contribution)
func CalculateAskerEloChange(askerElo int, qualityOfQuestion float64) int {
	// Small positive reward for asking good questions (max +5)
	delta := int(math.Round(qualityOfQuestion * 5.0))
	if delta > 5 {
		delta = 5
	}
	if delta < -2 {
		delta = -2
	}
	return delta
}

// DifficultyToElo maps question difficulty levels to Elo equivalents
func DifficultyToElo(difficulty string) int {
	switch difficulty {
	case "easy":
		return 1000
	case "medium":
		return 1400
	case "hard":
		return 1800
	case "expert":
		return 2200
	default:
		return 1200
	}
}

// expectedScore calculates the expected probability of winning (0-1)
func expectedScore(ratingA, ratingB float64) float64 {
	return 1.0 / (1.0 + math.Pow(10.0, (ratingB-ratingA)/400.0))
}

// dynamicKFactor adjusts volatility based on player experience and rating
func dynamicKFactor(elo, gamesPlayed int) float64 {
	k := BaseKFactor

	// New players have higher K-factor (faster rating adjustment)
	if gamesPlayed < 30 {
		k = MaxKFactor
	} else if gamesPlayed < 100 {
		k = BaseKFactor + 16.0
	}

	// High-rated players have lower K-factor (more stable)
	if elo > 2400 {
		k = math.Max(k*0.5, MinKFactor)
	} else if elo > 2000 {
		k = math.Max(k*0.75, MinKFactor)
	}

	return k
}

// ShouldRouteToUser determines if a question should appear in a user's feed
// based on their Elo rating and the question's requirements
func ShouldRouteToUser(userElo, questionMinElo int, questionDifficulty string) bool {
	diffElo := DifficultyToElo(questionDifficulty)

	// User must meet minimum Elo requirement
	if userElo < questionMinElo {
		return false
	}

	// Don't show trivial questions to very high-rated users (noise reduction)
	if userElo > diffElo+800 {
		return false
	}

	return true
}

// GetMatchedExperts returns a scoring function for ranking potential solvers
func ExpertMatchScore(userElo, questionDiffElo int) float64 {
	diff := math.Abs(float64(userElo - questionDiffElo))

	// Ideal match: solver is 200-600 Elo above question difficulty
	idealDiff := float64(userElo) - float64(questionDiffElo)
	if idealDiff >= 200 && idealDiff <= 600 {
		return 1.0
	}

	// Penalty for being too far above or below
	if idealDiff > 600 {
		return math.Max(0.3, 1.0-diff/1000.0)
	}

	return math.Max(0.1, 1.0-diff/800.0)
}

// IsSuperPoolEligible returns true if a user qualifies for the high-stake Legend Super Bounty pool (Elo >= 2000).
func IsSuperPoolEligible(userElo int) bool {
	return userElo >= 2000
}

// CalibrateSeasonElo performs a soft reset toward the mid-tier baseline (1200) at the start of a new competitive season.
// Ratings above or below 1200 are compressed toward 1200 by a seasonal damping coefficient (25%).
func CalibrateSeasonElo(currentElo int) int {
	baseline := 1200
	if currentElo == baseline {
		return currentElo
	}
	diff := float64(currentElo - baseline)
	// Compress difference by 25% (retain 75% of achievement)
	newElo := baseline + int(math.Round(diff*0.75))
	if newElo < MinElo {
		return MinElo
	}
	if newElo > MaxElo {
		return MaxElo
	}
	return newElo
}

// CalculateSuperBountyMultiplier applies a bounty multiplier for solving challenges in the Super Pool
func CalculateSuperBountyMultiplier(solverElo int, difficulty string) float64 {
	if !IsSuperPoolEligible(solverElo) {
		return 1.0
	}
	if difficulty == "expert" {
		return 1.5 // +50% bonus token rewards for Legend solvers tackling expert leaks
	}
	if difficulty == "hard" {
		return 1.25
	}
	return 1.1
}
