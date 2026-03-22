package http

import (
	"net/http"

	"github.com/sirupsen/logrus"
	"singularity.com/pr4/services/auth/internal/service"
	sharedlogger "singularity.com/pr4/shared/logger"
	"singularity.com/pr4/shared/middleware"
)

func NewRouter(log *logrus.Logger) http.Handler {
	authService := service.NewAuthService()
	handler := NewHandler(authService)

	serviceLog := sharedlogger.WithService(log, "auth")

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/auth/login", handler.Login)
	mux.HandleFunc("/v1/auth/verify", handler.Verify)

	return middleware.RequestID(middleware.AccessLog(serviceLog)(mux))
}
