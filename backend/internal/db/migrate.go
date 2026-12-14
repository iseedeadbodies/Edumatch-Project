// Package db отвечает за подключение к PostgreSQL и применение миграций.
package db

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("подключение к PostgreSQL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("PostgreSQL не отвечает: %w", err)
	}
	return pool, nil
}

// Migrate применяет ещё не применённые *.sql файлы из files в алфавитном порядке.
// Каждая миграция выполняется в своей транзакции и записывается в schema_migrations.
func Migrate(ctx context.Context, pool *pgxpool.Pool, files fs.FS) error {
	if err := archiveLegacySchema(ctx, pool); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		body, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("миграция %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		log.Printf("применена миграция %s", name)
	}
	return nil
}

// LegacySchema — схема, куда переносятся таблицы первой версии проекта.
const LegacySchema = "legacy"

// archiveLegacySchema переносит таблицы первой версии проекта (созданные вручную,
// без записей в schema_migrations) в схему legacy. Данные не удаляются, а новые миграции
// применяются к пустой схеме public без конфликтов имён.
func archiveLegacySchema(ctx context.Context, pool *pgxpool.Pool) error {
	// Миграции считаются применёнными, если в schema_migrations есть хотя бы одна запись.
	// Пустая schema_migrations могла остаться от неудачного запуска на старой базе.
	var migrated bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass('public.schema_migrations') IS NOT NULL`).Scan(&migrated); err != nil {
		return err
	}
	if migrated {
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.schema_migrations)`).Scan(&migrated); err != nil {
			return err
		}
	}
	var hasTables bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_tables
		WHERE schemaname = 'public' AND tablename <> 'schema_migrations')`).Scan(&hasTables); err != nil {
		return err
	}
	if migrated || !hasTables {
		return nil
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if _, err := tx.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS `+LegacySchema); err != nil {
		return fmt.Errorf("создание схемы %s: %w", LegacySchema, err)
	}
	if _, err := tx.Exec(ctx, `DO $$ DECLARE t text; BEGIN
		FOR t IN SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'schema_migrations'
		LOOP EXECUTE format('ALTER TABLE public.%I SET SCHEMA `+LegacySchema+`', t); END LOOP; END $$`); err != nil {
		return fmt.Errorf("перенос старых таблиц: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Printf("таблицы старой версии перенесены в схему %s", LegacySchema)
	return nil
}
