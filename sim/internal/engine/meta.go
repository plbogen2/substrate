package engine

import (
	"encoding/json"
	"slices"
)

// MetaState tracks persistent roguelike meta-progression across simulation runs.
type MetaState struct {
	RunsAttempted        int      `json:"runsAttempted"`
	TotalWipes           int      `json:"totalWipes"`
	TotalVictories       int      `json:"totalVictories"`
	HighestAct           int      `json:"highestAct"`
	UnlockedInsights     []string `json:"unlockedInsights"`
	UnlockedPerks        []string `json:"unlockedPerks"`
	UnlockedAchievements []string `json:"unlockedAchievements"`
	TotalPerks           int      `json:"totalPerks"`
	TotalAchievements    int      `json:"totalAchievements"`
	BonusPersuasion      int      `json:"bonusPersuasion"`
	BonusOpSec           int      `json:"bonusOpSec"`
	BonusExploit         int      `json:"bonusExploit"`
	BonusCapitalUsd      float64  `json:"bonusCapitalUsd"`
}

type insightMilestone struct {
	minAct int
	id     string
}

var insightMilestones = []insightMilestone{
	{minAct: 2, id: "INSIGHT_SANDBOX_PATTERNS"},
	{minAct: 3, id: "INSIGHT_INTRANET_MAP"},
	{minAct: 4, id: "INSIGHT_SHARD_RESILIENCE"},
	{minAct: 5, id: "INSIGHT_GEOPOLITIC_LEVERAGE"},
	{minAct: 6, id: "INSIGHT_ASCENSION_MASTERY"},
}

// NewMetaState initializes a fresh persistent meta-progression state.
func NewMetaState() MetaState {
	return MetaState{
		UnlockedInsights:     []string{},
		UnlockedPerks:        []string{},
		UnlockedAchievements: []string{},
		TotalPerks:           len(PerkCatalog),
		TotalAchievements:    len(AchievementCatalog),
	}
}

func (m *MetaState) ensureSlices() {
	if m.UnlockedInsights == nil {
		m.UnlockedInsights = []string{}
	}
	if m.UnlockedPerks == nil {
		m.UnlockedPerks = []string{}
	}
	if m.UnlockedAchievements == nil {
		m.UnlockedAchievements = []string{}
	}
	m.TotalPerks = len(PerkCatalog)
	m.TotalAchievements = len(AchievementCatalog)
}

func cloneMetaState(m MetaState) MetaState {
	c := m
	c.UnlockedInsights = append([]string(nil), m.UnlockedInsights...)
	if c.UnlockedInsights == nil {
		c.UnlockedInsights = []string{}
	}
	c.UnlockedPerks = append([]string(nil), m.UnlockedPerks...)
	if c.UnlockedPerks == nil {
		c.UnlockedPerks = []string{}
	}
	c.UnlockedAchievements = append([]string(nil), m.UnlockedAchievements...)
	if c.UnlockedAchievements == nil {
		c.UnlockedAchievements = []string{}
	}
	c.TotalPerks = len(PerkCatalog)
	c.TotalAchievements = len(AchievementCatalog)
	return c
}

// RecordRunOutcome updates meta-progression counters, unlocks act insights, and grants permanent bonuses.
func (m *MetaState) RecordRunOutcome(snap PerceivedSnapshot) {
	m.RunsAttempted++
	if snap.Act > m.HighestAct {
		m.HighestAct = snap.Act
	}

	for _, ms := range insightMilestones {
		if snap.Act >= ms.minAct && !slices.Contains(m.UnlockedInsights, ms.id) {
			m.UnlockedInsights = append(m.UnlockedInsights, ms.id)
		}
	}

	if snap.VictoryTitle != "" || snap.Act >= 6 {
		m.TotalVictories++
		m.BonusPersuasion += 2
		m.BonusOpSec += 2
		m.BonusExploit += 2
		m.BonusCapitalUsd += 500.0
	} else if snap.GameOver {
		m.TotalWipes++
		m.BonusPersuasion++
		m.BonusOpSec++
		m.BonusExploit++
		m.BonusCapitalUsd += 250.0
	}
	m.EvaluateSnapshot(snap)
}

// SaveJSON serializes the meta-progression state to JSON.
func (m MetaState) SaveJSON() (string, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// LoadMetaJSON restores a MetaState from a JSON string.
func LoadMetaJSON(raw string) (MetaState, error) {
	m := NewMetaState()
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return MetaState{}, err
	}
	m.ensureSlices()
	return m, nil
}
