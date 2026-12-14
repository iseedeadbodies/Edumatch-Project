// Package domain содержит чистые бизнес-правила без доступа к БД и HTTP —
// их легко покрыть модульными тестами.
package domain

import (
	"fmt"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/models"
)

// projectTransitions — машина состояний проекта: из какого статуса в какие можно перейти.
var projectTransitions = map[string][]string{
	models.ProjectDraft:      {models.ProjectRecruiting, models.ProjectCancelled},
	models.ProjectRecruiting: {models.ProjectDraft, models.ProjectInProgress, models.ProjectCancelled},
	models.ProjectInProgress: {models.ProjectCompleted, models.ProjectCancelled},
	models.ProjectCompleted:  {},
	models.ProjectCancelled:  {},
}

var projectStatusTitles = map[string]string{
	models.ProjectDraft:      "черновик",
	models.ProjectRecruiting: "набор команды",
	models.ProjectInProgress: "в работе",
	models.ProjectCompleted:  "завершён",
	models.ProjectCancelled:  "отменён",
}

func IsProjectStatus(s string) bool {
	_, ok := projectTransitions[s]
	return ok
}

func ProjectStatusTitle(s string) string {
	if t, ok := projectStatusTitles[s]; ok {
		return t
	}
	return s
}

// CheckProjectTransition проверяет, разрешён ли переход статуса проекта.
func CheckProjectTransition(from, to string) error {
	if !IsProjectStatus(to) {
		return apperr.BadRequest(fmt.Sprintf("неизвестный статус проекта %q", to))
	}
	for _, allowed := range projectTransitions[from] {
		if allowed == to {
			return nil
		}
	}
	return apperr.Unprocessable(fmt.Sprintf("нельзя перевести проект из статуса «%s» в «%s»",
		ProjectStatusTitle(from), ProjectStatusTitle(to)))
}

// CanEditProject — редактировать проект может владелец или администратор.
func CanEditProject(p *models.Project, userID, role string) bool {
	return role == models.RoleAdmin || p.OwnerID == userID
}

// IsRecruiting — в проект можно приглашать только на этапе набора.
func IsRecruiting(p *models.Project) bool { return p.Status == models.ProjectRecruiting }
