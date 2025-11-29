package app

import (
	"log/slog"
	grpcapp "sso/internal/app/grpc"
	storage "sso/internal/app/storage"
	"time"
)
type App struct {
	GRPCSrv *grpcapp.App
}

func New(
	logger *slog.Logger,
	grpcPort int,
	storagePath string,
	tokenTTL time.Duration,
) *App {
	storageApp := storage.New(logger, storagePath)
    db := storageApp.MustRun()

	// TODO: init storage 

	// TODO: init auth service

	grpcApp := grpcapp.New(logger, grpcPort)

	return &App{
		GRPCSrv: grpcApp,
	}

}

