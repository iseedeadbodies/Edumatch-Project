package matching

import (
	"fmt"
	"sort"
	"strings"
)

type Assignment struct {
	RoleID    string  `json:"role_id"`
	RoleTitle string  `json:"role_title"`
	UserID    string  `json:"user_id"`
	Name      string  `json:"name"`
	Percent   float64 `json:"percent"`
}

type Unfilled struct {
	RoleID    string `json:"role_id"`
	RoleTitle string `json:"role_title"`
	Missing   int    `json:"missing"`
	Message   string `json:"message"`
}

type Variant struct {
	Title       string       `json:"title"`
	Assignments []Assignment `json:"assignments"`
	Unfilled    []Unfilled   `json:"unfilled"`
	AvgPercent  float64      `json:"avg_percent"`
}

type TeamOptions struct {
	Variants   int     // сколько вариантов нужно
	MinPercent float64 // кандидаты ниже порога не назначаются
	TopPerRole int     // сколько лучших кандидатов роли участвуют в переборе (0 — по умолчанию)
}

const (
	defaultTopPerRole = 5
	maxCombinations   = 50000 // защита от слишком долгого перебора
)

type slot struct {
	role  Role
	index int // номер места внутри роли
}

// BuildVariants собирает до opts.Variants разных составов команды с наибольшим суммарным совпадением.
//
//   - Для каждого свободного места берутся лучшие кандидаты роли (выше порога MinPercent).
//   - Перебираются сочетания, в которых один студент занимает не больше одного места
//     (повторов студентов внутри варианта нет).
//   - Место остаётся пустым, только если на него не осталось подходящих кандидатов;
//     такая роль попадает в Unfilled с понятным сообщением.
//   - Сочетания сортируются по сумме процентов; берутся первые opts.Variants различных.
//
// ranked — отсортированные результаты Rank для каждой роли (ключ — ID роли).
func BuildVariants(roles []Role, ranked map[string][]Result, opts TeamOptions) ([]Variant, []string) {
	top := opts.TopPerRole
	if top <= 0 {
		top = defaultTopPerRole
	}
	eligible := map[string][]Result{}
	var slots []slot
	for _, r := range roles {
		for _, res := range ranked[r.ID] {
			if res.Percent >= opts.MinPercent && len(eligible[r.ID]) < top+r.OpenSlots {
				eligible[r.ID] = append(eligible[r.ID], res)
			}
		}
		for i := 0; i < r.OpenSlots; i++ {
			slots = append(slots, slot{role: r, index: i})
		}
	}
	if len(slots) == 0 {
		return []Variant{}, []string{"все роли уже укомплектованы"}
	}

	type combo struct {
		picks []*Result // nil — место не закрыто
		total float64
	}
	var combos []combo
	picks := make([]*Result, len(slots))
	used := map[string]bool{}
	lastIdx := map[string]int{} // для мест одной роли кандидаты идут по возрастанию индекса — без перестановок

	var dfs func(i int, total float64)
	dfs = func(i int, total float64) {
		if len(combos) >= maxCombinations {
			return
		}
		if i == len(slots) {
			combos = append(combos, combo{picks: append([]*Result(nil), picks...), total: total})
			return
		}
		roleID := slots[i].role.ID
		start := 0
		if slots[i].index > 0 {
			start = lastIdx[roleID] + 1
		}
		placed := false
		for j := start; j < len(eligible[roleID]); j++ {
			c := &eligible[roleID][j]
			if used[c.UserID] {
				continue
			}
			placed = true
			used[c.UserID] = true
			prev := lastIdx[roleID]
			lastIdx[roleID] = j
			picks[i] = c
			dfs(i+1, total+c.Percent)
			lastIdx[roleID] = prev
			used[c.UserID] = false
		}
		if !placed { // свободных подходящих кандидатов нет — место остаётся пустым
			picks[i] = nil
			prev := lastIdx[roleID]
			lastIdx[roleID] = len(eligible[roleID])
			dfs(i+1, total)
			lastIdx[roleID] = prev
		}
	}
	dfs(0, 0)

	sort.SliceStable(combos, func(i, j int) bool { return combos[i].total > combos[j].total })
	var variants []Variant
	seen := map[string]bool{}
	for _, cb := range combos {
		if len(variants) == opts.Variants {
			break
		}
		v := toVariant(slots, cb.picks, eligible)
		key := variantKey(v)
		if seen[key] {
			continue
		}
		seen[key] = true
		v.Title = fmt.Sprintf("Вариант %d", len(variants)+1)
		variants = append(variants, v)
	}
	var notes []string
	if len(variants) < opts.Variants {
		notes = append(notes, fmt.Sprintf("удалось собрать только %d разных вариант(а) из %d: не хватает подходящих кандидатов",
			len(variants), opts.Variants))
	}
	return variants, notes
}

func toVariant(slots []slot, picks []*Result, eligible map[string][]Result) Variant {
	v := Variant{Assignments: []Assignment{}, Unfilled: []Unfilled{}}
	missing := map[string]int{}
	var order []Role
	for i, sl := range slots {
		if picks[i] == nil {
			if missing[sl.role.ID] == 0 {
				order = append(order, sl.role)
			}
			missing[sl.role.ID]++
			continue
		}
		v.Assignments = append(v.Assignments, Assignment{RoleID: sl.role.ID, RoleTitle: sl.role.Title,
			UserID: picks[i].UserID, Name: picks[i].Name, Percent: picks[i].Percent})
	}
	for _, role := range order {
		msg := fmt.Sprintf("Роль «%s» не закрыта: не хватает %d кандидат(ов) с достаточным совпадением", role.Title, missing[role.ID])
		if len(eligible[role.ID]) == 0 {
			msg = fmt.Sprintf("Роль «%s» не закрыта: нет кандидатов с нужными навыками — пригласите студента вручную или смягчите требования", role.Title)
		}
		v.Unfilled = append(v.Unfilled, Unfilled{RoleID: role.ID, RoleTitle: role.Title, Missing: missing[role.ID], Message: msg})
	}
	sort.SliceStable(v.Assignments, func(i, j int) bool { return v.Assignments[i].RoleTitle < v.Assignments[j].RoleTitle })
	if n := len(v.Assignments); n > 0 {
		total := 0.0
		for _, a := range v.Assignments {
			total += a.Percent
		}
		v.AvgPercent = round1(total / float64(n))
	}
	return v
}

func variantKey(v Variant) string {
	parts := make([]string, 0, len(v.Assignments))
	for _, a := range v.Assignments {
		parts = append(parts, a.RoleID+":"+a.UserID)
	}
	sort.Strings(parts)
	return strings.Join(parts, "|")
}
