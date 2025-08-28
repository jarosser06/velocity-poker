package domain

import "math"

type ScoreCalculator struct {
	config GameConfig
}

func NewScoreCalculator(config GameConfig) *ScoreCalculator {
	return &ScoreCalculator{config: config}
}

type ScoreResult struct {
	Points int
	Status ScoreStatus
}

func (sc *ScoreCalculator) CalculateTaskScore(size TShirtSize, blocksBid, blocksActual int) ScoreResult {
	if !size.Valid() || blocksBid < 1 {
		return ScoreResult{Points: 0, Status: StatusMiss}
	}

	sizePoints := size.Points()
	multiplier := sc.config.ScopeLevel.Multiplier()

	if blocksActual <= blocksBid {
		// Calculate with floating point precision and proper rounding
		floatPoints := math.Pow(float64(sizePoints), 2) * float64(multiplier) / float64(blocksBid)
		points := int(math.Round(floatPoints))
		if blocksActual < blocksBid {
			return ScoreResult{Points: points, Status: StatusBeat}
		}
		return ScoreResult{Points: points, Status: StatusHit}
	}

	blocksMissed := blocksActual - blocksBid
	penaltyPoints := sizePoints - blocksMissed
	if penaltyPoints < 0 {
		penaltyPoints = 0
	}

	return ScoreResult{Points: penaltyPoints, Status: StatusMiss}
}

func (sc *ScoreCalculator) CalculateBonusScore(bonusType BonusType) int {
	if !bonusType.Valid() {
		return 0
	}
	return bonusType.Points()
}

type PlayerStats struct {
	Username         string  `json:"username"`
	TotalPoints      int     `json:"total_points"`
	RoundsPlayed     int     `json:"rounds_played"`
	AveragePoints    float64 `json:"average_points"`
	TasksCompleted   int     `json:"tasks_completed"`
	HitRate          float64 `json:"hit_rate"`
	TotalBlocksBid   int     `json:"total_blocks_bid"`
	TotalBlocksUsed  int     `json:"total_blocks_used"`
	EfficiencyRatio  float64 `json:"efficiency_ratio"`
}

func CalculatePlayerStats(events []RoundEvent) PlayerStats {
	stats := PlayerStats{}
	totalTasks := 0
	totalHits := 0
	totalBlocksBid := 0
	totalBlocksUsed := 0

	for _, event := range events {
		if event.Type == EventScore {
			stats.TotalPoints += event.Points
			totalTasks++

			if event.BlocksBid != nil {
				totalBlocksBid += *event.BlocksBid
			}
			if event.BlocksActual != nil {
				totalBlocksUsed += *event.BlocksActual
			}
			if event.Status != nil && (*event.Status == string(StatusHit) || *event.Status == string(StatusBeat)) {
				totalHits++
			}
		} else if event.Type == EventBonus {
			stats.TotalPoints += event.Points
		}
	}

	stats.TasksCompleted = totalTasks
	if totalTasks > 0 {
		stats.HitRate = float64(totalHits) / float64(totalTasks) * 100
	}

	stats.TotalBlocksBid = totalBlocksBid
	stats.TotalBlocksUsed = totalBlocksUsed
	if totalBlocksUsed > 0 {
		stats.EfficiencyRatio = float64(totalBlocksBid) / float64(totalBlocksUsed)
	}

	return stats
}