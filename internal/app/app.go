package app

import (
	"log/slog"
	grpcapp "sso/internal/app/grpc"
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
	// TODO: init storage 

	// TODO: init auth service

	grpcApp := grpcapp.New(logger, grpcPort)

	return &App{
		GRPCSrv: grpcApp,
	}

}

