// Package seed заполняет базу демонстрационными данными:
// 12 пользователей (куратор, два автора, девять студентов) и 4 проекта в разных статусах.
package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// DefaultPassword — пароль демо-пользователей, если SEED_PASSWORD не задан.
const DefaultPassword = "demo12345"

type skill struct {
	name     string
	level    int
	evidence string // "", github, portfolio, certificate, peer_review
	verified bool
}

type user struct {
	email, name, role, university string
	course, hours                 int
	about, github                 string
	skills                        []skill
}

type requirement struct {
	skill          string
	minLevel, wght int
}

type role struct {
	title        string
	hours, slots int
	reqs         []requirement
}

type project struct {
	owner, title, description, status string
	deadlineDays                      int
	roles                             []role
	team                              map[string]string // email студента → название роли
}

var users = []user{
	{email: "admin@edumatch.local", name: "Куратор Ирина Петровна", role: "admin", university: "КазНУ"},
	{email: "author@edumatch.local", name: "Алексей Автор", role: "author", university: "КазНУ",
		about: "Преподаватель, веду студенческие проекты по веб-разработке"},
	{email: "author2@edumatch.local", name: "Мария Наставник", role: "author", university: "МУИТ",
		about: "Тимлид, ищу студентов в pet-проекты"},
	{email: "aida@edumatch.local", name: "Аида Сапарова", role: "student", university: "КазНУ", course: 3, hours: 15,
		about: "Фронтенд, люблю аккуратные интерфейсы", github: "https://github.com/aida-dev",
		skills: []skill{{"React", 5, "github", true}, {"JavaScript", 5, "github", true}, {"CSS", 4, "portfolio", true}, {"Figma", 3, "", false}}},
	{email: "bekzat@edumatch.local", name: "Бекзат Ермеков", role: "student", university: "КазНУ", course: 4, hours: 20,
		about: "Бэкенд на Go", github: "https://github.com/bekzat-go",
		skills: []skill{{"Go", 5, "github", true}, {"PostgreSQL", 4, "certificate", true}, {"Docker", 4, "", false}, {"REST API", 4, "", false}}},
	{email: "dana@edumatch.local", name: "Дана Ким", role: "student", university: "МУИТ", course: 2, hours: 10,
		about:  "Начинающий фронтендер",
		skills: []skill{{"React", 4, "", false}, {"JavaScript", 4, "", false}, {"CSS", 5, "", false}}},
	{email: "ernar@edumatch.local", name: "Ернар Тулегенов", role: "student", university: "МУИТ", course: 3, hours: 12,
		about:  "Go и Python, интересуюсь ML",
		skills: []skill{{"Go", 4, "", false}, {"Python", 5, "certificate", true}, {"PostgreSQL", 3, "", false}, {"Docker", 3, "", false}}},
	{email: "zhanna@edumatch.local", name: "Жанна Омарова", role: "student", university: "КазНУ", course: 3, hours: 8,
		about: "UI/UX дизайнер", github: "",
		skills: []skill{{"Figma", 5, "portfolio", true}, {"UI/UX", 5, "portfolio", true}, {"CSS", 3, "", false}}},
	{email: "ilyas@edumatch.local", name: "Ильяс Нурланов", role: "student", university: "AITU", course: 2, hours: 15,
		about:  "Тестирование и DevOps",
		skills: []skill{{"Docker", 5, "certificate", true}, {"Linux", 4, "", false}, {"Python", 3, "", false}, {"QA", 4, "", false}}},
	{email: "kamila@edumatch.local", name: "Камила Ахметова", role: "student", university: "AITU", course: 4, hours: 20,
		about:  "Фулстек: React + Go",
		skills: []skill{{"React", 3, "", false}, {"Go", 3, "", false}, {"PostgreSQL", 4, "", false}, {"JavaScript", 4, "", false}}},
	{email: "nurlan@edumatch.local", name: "Нурлан Сериков", role: "student", university: "КазНУ", course: 1, hours: 6,
		about:  "Первокурсник, учу Python",
		skills: []skill{{"Python", 2, "", false}, {"Linux", 2, "", false}}},
	{email: "olga@edumatch.local", name: "Ольга Ли", role: "student", university: "МУИТ", course: 3, hours: 10,
		about:  "QA-инженер, автотесты на Python",
		skills: []skill{{"QA", 5, "certificate", false}, {"Python", 4, "", false}, {"Figma", 2, "", false}}},
}

var projects = []project{
	{owner: "author@edumatch.local", title: "Платформа учёта посещаемости",
		description: "Веб-приложение для отметки посещаемости по QR-коду: React-клиент, Go API, PostgreSQL.",
		status:      "recruiting", deadlineDays: 60,
		roles: []role{
			{"Frontend-разработчик", 10, 1, []requirement{{"React", 4, 3}, {"JavaScript", 3, 2}, {"CSS", 3, 1}}},
			{"Backend-разработчик", 15, 1, []requirement{{"Go", 4, 3}, {"PostgreSQL", 3, 2}, {"Docker", 2, 1}}},
			{"Дизайнер", 6, 1, []requirement{{"Figma", 4, 2}, {"UI/UX", 3, 2}}},
		}},
	{owner: "author2@edumatch.local", title: "Чат-бот для приёмной комиссии",
		description: "Telegram-бот, отвечающий абитуриентам на частые вопросы. Python + PostgreSQL.",
		status:      "recruiting", deadlineDays: 45,
		roles: []role{
			{"Python-разработчик", 12, 2, []requirement{{"Python", 3, 3}, {"PostgreSQL", 2, 1}}},
			{"Тестировщик", 6, 1, []requirement{{"QA", 3, 2}, {"Python", 2, 1}}},
			{"ML-инженер", 10, 1, []requirement{{"Machine Learning", 3, 3}, {"Python", 4, 2}}},
		}},
	{owner: "author@edumatch.local", title: "Сайт студенческого клуба",
		description: "Лендинг и афиша мероприятий клуба. Проект завершён — участники могут оставить peer review.",
		status:      "completed", deadlineDays: -5,
		roles: []role{
			{"Frontend-разработчик", 8, 1, []requirement{{"React", 3, 2}, {"CSS", 3, 1}}},
			{"DevOps", 4, 1, []requirement{{"Docker", 3, 2}, {"Linux", 3, 1}}},
		},
		team: map[string]string{"kamila@edumatch.local": "Frontend-разработчик", "ilyas@edumatch.local": "DevOps"}},
	{owner: "author2@edumatch.local", title: "Мобильное расписание",
		description: "Черновик: приложение с расписанием занятий.", status: "draft", deadlineDays: 90,
		roles: []role{{"Frontend-разработчик", 10, 1, []requirement{{"React", 3, 2}}}}},
}

// Exists сообщает, есть ли уже демо-данные в базе.
func Exists(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, users[0].email).Scan(&exists)
	return exists, err
}

// Empty сообщает, что в базе нет ни одного пользователя.
func Empty(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	var any bool
	err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&any)
	return !any, err
}

// Reset очищает все таблицы, кроме schema_migrations.
func Reset(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `DO $$ DECLARE t text; BEGIN
		FOR t IN SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'schema_migrations'
		LOOP EXECUTE format('TRUNCATE TABLE %I RESTART IDENTITY CASCADE', t); END LOOP; END $$`)
	return err
}

// Insert добавляет демо-данные одной транзакцией.
func Insert(ctx context.Context, pool *pgxpool.Pool, password string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			se, ok := r.(seedError)
			if !ok {
				panic(r)
			}
			err = fmt.Errorf("seed: %w", se.err)
		}
	}()
	if password == "" {
		password = DefaultPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	ids := map[string]string{}
	for _, u := range users {
		var id string
		must(tx.QueryRow(ctx, `INSERT INTO users (email, password_hash, full_name, role, university, course, about_me, github_url, hours_per_week)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
			u.email, string(hash), u.name, u.role, u.university, u.course, u.about, u.github, u.hours).Scan(&id))
		ids[u.email] = id
		for _, s := range u.skills {
			sid := skillID(ctx, tx, s.name)
			url := ""
			if s.evidence != "" {
				url = "https://example.com/evidence/" + s.evidence
			}
			var verifiedAt *time.Time
			if s.verified {
				now := time.Now()
				verifiedAt = &now
			}
			must2(tx.Exec(ctx, `INSERT INTO user_skills (user_id, skill_id, level, evidence_type, evidence_url, verified, verified_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, sid, s.level, s.evidence, url, s.verified, verifiedAt))
		}
	}
	for _, p := range projects {
		var pid string
		deadline := time.Now().AddDate(0, 0, p.deadlineDays)
		must(tx.QueryRow(ctx, `INSERT INTO projects (owner_id, title, description, status, starts_on, deadline)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, ids[p.owner], p.title, p.description, p.status,
			time.Now().AddDate(0, 0, -30), deadline).Scan(&pid))
		roleIDs := map[string]string{}
		for _, r := range p.roles {
			var rid string
			must(tx.QueryRow(ctx, `INSERT INTO project_roles (project_id, title, hours_per_week, slots)
				VALUES ($1,$2,$3,$4) RETURNING id`, pid, r.title, r.hours, r.slots).Scan(&rid))
			roleIDs[r.title] = rid
			for _, q := range r.reqs {
				must2(tx.Exec(ctx, `INSERT INTO role_requirements (role_id, skill_id, min_level, weight) VALUES ($1,$2,$3,$4)`,
					rid, skillID(ctx, tx, q.skill), q.minLevel, q.wght))
			}
		}
		for email, roleTitle := range p.team {
			must2(tx.Exec(ctx, `INSERT INTO team_members (project_id, user_id, role_id) VALUES ($1,$2,$3)`,
				pid, ids[email], roleIDs[roleTitle]))
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Printf("демо-данные созданы: %d пользователей, %d проекта", len(users), len(projects))
	return nil
}

func skillID(ctx context.Context, tx pgx.Tx, name string) int {
	var id int
	must(tx.QueryRow(ctx, `INSERT INTO skills (name) VALUES ($1)
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, name).Scan(&id))
	return id
}

// seedError оборачивает ошибку SQL, чтобы Insert мог вернуть её через recover.
type seedError struct{ err error }

func must(err error) {
	if err != nil {
		panic(seedError{err})
	}
}

func must2(_ any, err error) { must(err) }
