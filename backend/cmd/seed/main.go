// Команда seed заполняет базу демонстрационными данными.
//
//	go run ./cmd/seed          — добавить данные, если их ещё нет
//	go run ./cmd/seed -reset   — очистить все таблицы и заполнить заново
//
// Пароль всех демо-пользователей задаётся переменной SEED_PASSWORD (по умолчанию demo12345).
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/edumatch/backend/internal/config"
	"github.com/edumatch/backend/internal/db"
	"github.com/edumatch/backend/internal/seed"
	"github.com/edumatch/backend/migrations"
)

func main() {
	reset := flag.Bool("reset", false, "очистить все данные перед заполнением")
	flag.Parse()
	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		log.Fatal(err)
	}
	if *reset {
		if err := seed.Reset(ctx, pool); err != nil {
			log.Fatal(err)
		}
		log.Println("база очищена")
	}
	exists, err := seed.Exists(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	if exists {
		log.Println("демо-данные уже есть; для пересоздания запустите с флагом -reset")
		return
	}
	if err := seed.Insert(ctx, pool, os.Getenv("SEED_PASSWORD")); err != nil {
		log.Fatal(err)
	}
}
