// Package matching — алгоритм подбора кандидатов на роль и сборки вариантов команды.
// Пакет не знает про БД и HTTP: на вход данные, на выход результат с объяснением.
package matching

import (
	"fmt"
	"math"
	"sort"
)

// Weights — настраиваемые коэффициенты (берутся из config.MatchingConfig).
type Weights struct {
	MaxLevel         int
	UnverifiedFactor float64 // неподтверждённый навык засчитывается с этим множителем
	BelowMinPenalty  float64 // множитель, если уровень ниже минимального
	HoursPenalty     float64 // множитель, если у студента меньше свободных часов, чем нужно роли
}

type Requirement struct {
	SkillID  int
	Skill    string
	MinLevel int
	Weight   int
}

type Role struct {
	ID           string
	Title        string
	HoursPerWeek int
	OpenSlots    int
	Requirements []Requirement
}

type CandidateSkill struct {
	Level    int
	Verified bool
	Evidence string
}

type Candidate struct {
	UserID       string
	Name         string
	HoursPerWeek int // 0 — студент не указал
	Skills       map[int]CandidateSkill
}

// Reason — одна строка объяснения оценки.
type Reason struct {
	Kind   string  `json:"kind"` // match | partial | missing | penalty | info
	Text   string  `json:"text"`
	Points float64 `json:"points"` // вклад в итоговый процент
}

type Result struct {
	UserID   string   `json:"user_id"`
	Name     string   `json:"name"`
	Percent  float64  `json:"percent"`
	Verified int      `json:"verified_skills"` // сколько требуемых навыков подтверждено
	Missing  int      `json:"missing_skills"`  // сколько требуемых навыков нет совсем
	Reasons  []Reason `json:"reasons"`
}

var evidenceTitles = map[string]string{
	"github": "GitHub", "portfolio": "портфолио", "certificate": "сертификат", "peer_review": "peer review",
}

// Score считает процент совпадения кандидата с ролью.
//
// Для каждого требуемого навыка: вклад = вес × (уровень / MaxLevel) × множители,
// где множитель UnverifiedFactor применяется к неподтверждённому навыку,
// BelowMinPenalty — если уровень ниже минимального. Итог — сумма вкладов / сумма весов × 100.
// Если студент готов уделять меньше часов, чем требует роль, итог умножается на HoursPenalty.
func Score(role Role, c Candidate, w Weights) Result {
	res := Result{UserID: c.UserID, Name: c.Name, Reasons: []Reason{}}
	totalWeight := 0
	for _, rq := range role.Requirements {
		totalWeight += rq.Weight
	}
	if totalWeight == 0 {
		res.Reasons = append(res.Reasons, Reason{Kind: "info", Text: "у роли нет требований к навыкам"})
		return res
	}
	sum := 0.0
	for _, rq := range role.Requirements {
		share := float64(rq.Weight) / float64(totalWeight) * 100 // максимум, который даёт этот навык
		s, ok := c.Skills[rq.SkillID]
		if !ok {
			res.Missing++
			res.Reasons = append(res.Reasons, Reason{Kind: "missing",
				Text: fmt.Sprintf("%s: навыка нет (нужен уровень от %d) — 0 из %.0f%%", rq.Skill, rq.MinLevel, share)})
			continue
		}
		factor := 1.0
		verification := "подтверждён"
		if s.Verified {
			res.Verified++
			if t, ok := evidenceTitles[s.Evidence]; ok {
				verification += " (" + t + ")"
			}
		} else {
			factor *= w.UnverifiedFactor
			verification = fmt.Sprintf("не подтверждён, ×%.2g", w.UnverifiedFactor)
		}
		kind := "match"
		levelNote := ""
		if s.Level < rq.MinLevel {
			factor *= w.BelowMinPenalty
			kind = "partial"
			levelNote = fmt.Sprintf(", ниже требуемого %d, ×%.2g", rq.MinLevel, w.BelowMinPenalty)
		}
		points := share * float64(s.Level) / float64(w.MaxLevel) * factor
		sum += points
		res.Reasons = append(res.Reasons, Reason{Kind: kind, Points: round1(points),
			Text: fmt.Sprintf("%s: уровень %d/%d%s, %s — +%.1f из %.0f%%",
				rq.Skill, s.Level, w.MaxLevel, levelNote, verification, points, share)})
	}
	if c.HoursPerWeek > 0 && c.HoursPerWeek < role.HoursPerWeek {
		before := sum
		sum *= w.HoursPenalty
		res.Reasons = append(res.Reasons, Reason{Kind: "penalty", Points: round1(sum - before),
			Text: fmt.Sprintf("готов(а) уделять %d ч/нед, роли нужно %d — ×%.2g", c.HoursPerWeek, role.HoursPerWeek, w.HoursPenalty)})
	} else if c.HoursPerWeek == 0 {
		res.Reasons = append(res.Reasons, Reason{Kind: "info", Text: "свободное время в профиле не указано"})
	}
	res.Percent = round1(sum)
	return res
}

// Rank оценивает всех кандидатов и сортирует: процент ↓, подтверждённые навыки ↓, имя.
func Rank(role Role, candidates []Candidate, w Weights) []Result {
	out := make([]Result, 0, len(candidates))
	for _, c := range candidates {
		out = append(out, Score(role, c, w))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Percent != out[j].Percent {
			return out[i].Percent > out[j].Percent
		}
		if out[i].Verified != out[j].Verified {
			return out[i].Verified > out[j].Verified
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
