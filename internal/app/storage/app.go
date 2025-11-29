// internal/app/storage/app.go
package storageapp

import (
    "database/sql"
    "fmt"
    "log/slog"
	"time"
    
    _ "github.com/mattn/go-sqlite3"
)

type App struct {
    logger *slog.Logger
    db     *sql.DB
    path   string
}

func New(logger *slog.Logger, storagePath string) *App {
    return &App{
        logger: logger,
        path:   storagePath,
    }
}

func (a *App) MustRun() *sql.DB {
    if err := a.Run(); err != nil {
        panic(err)
    }
    return a.db
}

func (a *App) Run() error {
    const op = "storageapp.Run"
    
    log := a.logger.With(slog.String("op", op))
    log.Info("Initializing storage...", slog.String("path", a.path))
    
    db, err := sql.Open("sqlite3", a.path)
    if err != nil {
        return fmt.Errorf("%s: failed to open database: %w", op, err)
    }
    
    if err := db.Ping(); err != nil {
        db.Close()
        return fmt.Errorf("%s: failed to ping database: %w", op, err)
    }
    
    db.SetMaxOpenConns(1)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)
    
    a.db = db
    log.Info("Storage initialized successfully")
    
    return nil
}

func (a *App) Stop() {
    const op = "storageapp.Stop"
    
    log := a.logger.With(slog.String("op", op))
    log.Info("Closing storage connections...")
    
    if a.db != nil {
        if err := a.db.Close(); err != nil {
            log.Error("Failed to close database", slog.String("error", err.Error()))
        } else {
            log.Info("Storage connections closed")
        }
    }
}

func (a *App) DB() *sql.DB {
    return a.db
}