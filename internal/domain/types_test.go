package domain

import "testing"

func TestTShirtSizePoints(t *testing.T) {
	tests := []struct {
		size   TShirtSize
		points int
	}{
		{SizeS, 1},
		{SizeM, 2},
		{SizeL, 3},
		{SizeXL, 4},
		{SizeXXL, 5},
		{"invalid", 0},
	}

	for _, test := range tests {
		if got := test.size.Points(); got != test.points {
			t.Errorf("TShirtSize(%s).Points() = %d, want %d", test.size, got, test.points)
		}
	}
}

func TestTShirtSizeValid(t *testing.T) {
	tests := []struct {
		size  TShirtSize
		valid bool
	}{
		{SizeS, true},
		{SizeM, true},
		{SizeL, true},
		{SizeXL, true},
		{SizeXXL, true},
		{"invalid", false},
		{"", false},
	}

	for _, test := range tests {
		if got := test.size.Valid(); got != test.valid {
			t.Errorf("TShirtSize(%s).Valid() = %t, want %t", test.size, got, test.valid)
		}
	}
}

func TestScopeLevelMultiplier(t *testing.T) {
	tests := []struct {
		scope      ScopeLevel
		multiplier int
	}{
		{ScopeTask, 1},
		{ScopeStory, 2},
		{ScopeEpic, 4},
		{"invalid", 0},
	}

	for _, test := range tests {
		if got := test.scope.Multiplier(); got != test.multiplier {
			t.Errorf("ScopeLevel(%s).Multiplier() = %d, want %d", test.scope, got, test.multiplier)
		}
	}
}

func TestScopeLevelValid(t *testing.T) {
	tests := []struct {
		scope ScopeLevel
		valid bool
	}{
		{ScopeTask, true},
		{ScopeStory, true},
		{ScopeEpic, true},
		{"invalid", false},
		{"", false},
	}

	for _, test := range tests {
		if got := test.scope.Valid(); got != test.valid {
			t.Errorf("ScopeLevel(%s).Valid() = %t, want %t", test.scope, got, test.valid)
		}
	}
}

func TestBonusTypePoints(t *testing.T) {
	tests := []struct {
		bonus  BonusType
		points int
	}{
		{BonusAutonomous, 25},
		{BonusHumanLoop, 10},
		{"invalid", 0},
	}

	for _, test := range tests {
		if got := test.bonus.Points(); got != test.points {
			t.Errorf("BonusType(%s).Points() = %d, want %d", test.bonus, got, test.points)
		}
	}
}

func TestBonusTypeValid(t *testing.T) {
	tests := []struct {
		bonus BonusType
		valid bool
	}{
		{BonusAutonomous, true},
		{BonusHumanLoop, true},
		{"invalid", false},
		{"", false},
	}

	for _, test := range tests {
		if got := test.bonus.Valid(); got != test.valid {
			t.Errorf("BonusType(%s).Valid() = %t, want %t", test.bonus, got, test.valid)
		}
	}
}