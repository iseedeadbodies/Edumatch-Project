package matching

import (
	"strings"
	"testing"
)

var w = Weights{MaxLevel: 5, UnverifiedFactor: 0.7, BelowMinPenalty: 0.5, HoursPenalty: 0.8}

const (
	goID = iota + 1
	sqlID
	reactID
	figmaID
)

func backendRole() Role {
	return Role{ID: "be", Title: "Backend", HoursPerWeek: 10, OpenSlots: 1, Requirements: []Requirement{
		{SkillID: goID, Skill: "Go", MinLevel: 3, Weight: 3},
		{SkillID: sqlID, Skill: "SQL", MinLevel: 2, Weight: 1},
	}}
}

func cand(id string, hours int, skills map[int]CandidateSkill) Candidate {
	return Candidate{UserID: id, Name: id, HoursPerWeek: hours, Skills: skills}
}

func TestScore_PerfectVerifiedCandidateGets100(t *testing.T) {
	c := cand("a", 20, map[int]CandidateSkill{goID: {5, true, "github"}, sqlID: {5, true, "certificate"}})
	if got := Score(backendRole(), c, w).Percent; got != 100 {
		t.Fatalf("ожидали 100%%, получили %v", got)
	}
}

func TestScore_VerifiedSkillBeatsUnverified(t *testing.T) {
	verified := cand("v", 10, map[int]CandidateSkill{goID: {4, true, "github"}, sqlID: {3, true, "github"}})
	unverified := cand("u", 10, map[int]CandidateSkill{goID: {4, false, ""}, sqlID: {3, false, ""}})
	sv, su := Score(backendRole(), verified, w), Score(backendRole(), unverified, w)
	if sv.Percent <= su.Percent {
		t.Fatalf("подтверждённый навык должен давать больше: %v <= %v", sv.Percent, su.Percent)
	}
	// множитель 0.7 к каждому навыку → итог ровно в 0.7 раза меньше
	if want := round1(sv.Percent * 0.7); su.Percent != want {
		t.Fatalf("ожидали %v для неподтверждённого, получили %v", want, su.Percent)
	}
}

func TestScore_MissingSkillGivesZeroAndReason(t *testing.T) {
	c := cand("a", 10, map[int]CandidateSkill{goID: {5, true, "github"}})
	r := Score(backendRole(), c, w)
	if r.Missing != 1 || r.Percent != 75 {
		t.Fatalf("ожидали 75%% и 1 отсутствующий навык, получили %v%% и %d", r.Percent, r.Missing)
	}
	if !hasReason(r, "missing", "SQL: навыка нет") {
		t.Fatalf("нет причины про отсутствующий навык: %+v", r.Reasons)
	}
}

func TestScore_BelowMinLevelIsPenalized(t *testing.T) {
	ok := cand("ok", 10, map[int]CandidateSkill{goID: {3, true, ""}})
	low := cand("low", 10, map[int]CandidateSkill{goID: {2, true, ""}})
	rOK, rLow := Score(backendRole(), ok, w), Score(backendRole(), low, w)
	// 75 × 3/5 = 45; 75 × 2/5 × 0.5 = 15
	if rOK.Percent != 45 || rLow.Percent != 15 {
		t.Fatalf("ожидали 45 и 15, получили %v и %v", rOK.Percent, rLow.Percent)
	}
	if !hasReason(rLow, "partial", "ниже требуемого 3") {
		t.Fatalf("нет причины про низкий уровень: %+v", rLow.Reasons)
	}
}

func TestScore_NotEnoughHoursPenalty(t *testing.T) {
	skills := map[int]CandidateSkill{goID: {5, true, ""}, sqlID: {5, true, ""}}
	r := Score(backendRole(), cand("busy", 5, skills), w)
	if r.Percent != 80 || !hasReason(r, "penalty", "5 ч/нед") {
		t.Fatalf("ожидали 80%% со штрафом за часы, получили %v %+v", r.Percent, r.Reasons)
	}
}

func TestRank_SortsByPercentThenVerified(t *testing.T) {
	list := Rank(backendRole(), []Candidate{
		cand("weak", 10, map[int]CandidateSkill{goID: {2, false, ""}}),
		cand("strong", 10, map[int]CandidateSkill{goID: {5, true, ""}, sqlID: {4, true, ""}}),
		cand("mid", 10, map[int]CandidateSkill{goID: {4, false, ""}, sqlID: {4, false, ""}}),
	}, w)
	if list[0].UserID != "strong" || list[1].UserID != "mid" || list[2].UserID != "weak" {
		t.Fatalf("неверный порядок: %s, %s, %s", list[0].UserID, list[1].UserID, list[2].UserID)
	}
}

func teamFixture() ([]Role, map[string][]Result) {
	fe := Role{ID: "fe", Title: "Frontend", HoursPerWeek: 10, OpenSlots: 1,
		Requirements: []Requirement{{SkillID: reactID, Skill: "React", MinLevel: 3, Weight: 1}}}
	be := backendRole()
	cands := []Candidate{
		// универсал: силён и в React, и в Go
		cand("uni", 20, map[int]CandidateSkill{reactID: {5, true, ""}, goID: {5, true, ""}, sqlID: {5, true, ""}}),
		cand("react1", 20, map[int]CandidateSkill{reactID: {5, true, ""}}),
		cand("react2", 20, map[int]CandidateSkill{reactID: {4, false, ""}}),
		cand("go1", 20, map[int]CandidateSkill{goID: {4, true, ""}, sqlID: {3, false, ""}}),
		cand("go2", 20, map[int]CandidateSkill{goID: {4, false, ""}, sqlID: {4, false, ""}}),
	}
	ranked := map[string][]Result{"fe": Rank(fe, cands, w), "be": Rank(be, cands, w)}
	return []Role{fe, be}, ranked
}

func TestBuildVariants_ThreeDistinctVariantsWithoutRepeats(t *testing.T) {
	roles, ranked := teamFixture()
	variants, _ := BuildVariants(roles, ranked, TeamOptions{Variants: 3, MinPercent: 30})
	if len(variants) != 3 {
		t.Fatalf("ожидали 3 варианта, получили %d", len(variants))
	}
	keys := map[string]bool{}
	for _, v := range variants {
		inTeam := map[string]bool{}
		for _, a := range v.Assignments {
			if inTeam[a.UserID] {
				t.Fatalf("%s: студент %s назначен дважды", v.Title, a.UserID)
			}
			inTeam[a.UserID] = true
		}
		if keys[variantKey(v)] {
			t.Fatalf("варианты повторяются: %+v", variants)
		}
		keys[variantKey(v)] = true
	}
}

func TestBuildVariants_UnfilledRoleHasMessage(t *testing.T) {
	roles, ranked := teamFixture()
	design := Role{ID: "ds", Title: "Дизайнер", HoursPerWeek: 5, OpenSlots: 1,
		Requirements: []Requirement{{SkillID: figmaID, Skill: "Figma", MinLevel: 3, Weight: 1}}}
	roles = append(roles, design)
	ranked["ds"] = []Result{{UserID: "react1", Name: "react1", Percent: 0}}
	variants, _ := BuildVariants(roles, ranked, TeamOptions{Variants: 3, MinPercent: 30})
	if len(variants) == 0 {
		t.Fatal("ожидали хотя бы один вариант")
	}
	u := variants[0].Unfilled
	if len(u) != 1 || u[0].RoleID != "ds" || !strings.Contains(u[0].Message, "не закрыта") {
		t.Fatalf("ожидали незакрытую роль «Дизайнер» с сообщением, получили %+v", u)
	}
}

func TestBuildVariants_BestVariantClosesScarceRole(t *testing.T) {
	// «uni» — единственный, кто подходит на Backend; жадный выбор отдал бы его во Frontend
	// и оставил Backend пустым. Лучший вариант должен закрыть обе роли.
	fe := Role{ID: "fe", Title: "Frontend", OpenSlots: 1, Requirements: []Requirement{{SkillID: reactID, Skill: "React", MinLevel: 1, Weight: 1}}}
	be := backendRole()
	cands := []Candidate{
		cand("uni", 20, map[int]CandidateSkill{reactID: {5, true, ""}, goID: {5, true, ""}, sqlID: {5, true, ""}}),
		cand("react", 20, map[int]CandidateSkill{reactID: {4, true, ""}}),
	}
	ranked := map[string][]Result{"fe": Rank(fe, cands, w), "be": Rank(be, cands, w)}
	variants, _ := BuildVariants([]Role{fe, be}, ranked, TeamOptions{Variants: 1, MinPercent: 30})
	if len(variants[0].Unfilled) != 0 {
		t.Fatalf("обе роли должны быть закрыты, незакрыто: %+v", variants[0].Unfilled)
	}
}

func TestBuildVariants_FewerVariantsWhenNoAlternatives(t *testing.T) {
	be := backendRole()
	ranked := map[string][]Result{"be": Rank(be, []Candidate{cand("only", 10, map[int]CandidateSkill{goID: {5, true, ""}})}, w)}
	variants, notes := BuildVariants([]Role{be}, ranked, TeamOptions{Variants: 3, MinPercent: 30})
	if len(variants) != 1 || len(notes) == 0 {
		t.Fatalf("ожидали 1 вариант и пояснение, получили %d и %v", len(variants), notes)
	}
}

func hasReason(r Result, kind, text string) bool {
	for _, re := range r.Reasons {
		if re.Kind == kind && strings.Contains(re.Text, text) {
			return true
		}
	}
	return false
}

func TestBuildVariants_MultiSlotRoleNoDuplicatePermutations(t *testing.T) {
	dev := Role{ID: "dev", Title: "Dev", OpenSlots: 2, Requirements: []Requirement{{SkillID: goID, Skill: "Go", MinLevel: 1, Weight: 1}}}
	cands := []Candidate{
		cand("a", 10, map[int]CandidateSkill{goID: {5, true, ""}}),
		cand("b", 10, map[int]CandidateSkill{goID: {4, true, ""}}),
		cand("c", 10, map[int]CandidateSkill{goID: {3, true, ""}}),
	}
	variants, _ := BuildVariants([]Role{dev}, map[string][]Result{"dev": Rank(dev, cands, w)}, TeamOptions{Variants: 3, MinPercent: 30})
	// из трёх кандидатов на 2 места ровно 3 различных пары: ab, ac, bc
	if len(variants) != 3 {
		t.Fatalf("ожидали 3 варианта, получили %d", len(variants))
	}
	if variants[0].AvgPercent < variants[1].AvgPercent || variants[1].AvgPercent < variants[2].AvgPercent {
		t.Fatalf("варианты должны идти по убыванию совпадения: %+v", variants)
	}
}
