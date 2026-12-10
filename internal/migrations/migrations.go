package migrations

import (
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"

	// 数据库驱动（database/sql 层，供 goose 使用）
	_ "github.com/glebarez/go-sqlite"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed sqlite/*.sql postgres/*.sql
var migrationFS embed.FS

// Run 执行当前方言的全部迁移。
func Run(cfg config.Config) error {
	var (
		driver  string
		dialect string
		dir     string
		dsn     string
	)
	switch cfg.DBDriver {
	case "postgres":
		driver, dialect, dir, dsn = "pgx", "postgres", "postgres", cfg.DBDSN
	default:
		driver, dialect, dir, dsn = "sqlite", "sqlite3", "sqlite", cfg.DBPath
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return fmt.Errorf("打开迁移数据库失败: %w", err)
	}
	defer db.Close()

	goose.SetBaseFS(migrationFS)
	if err := goose.SetDialect(dialect); err != nil {
		return fmt.Errorf("设置迁移方言失败: %w", err)
	}
	if err := goose.Up(db, dir); err != nil {
		return fmt.Errorf("执行数据库迁移失败: %w", err)
	}
	return nil
}
