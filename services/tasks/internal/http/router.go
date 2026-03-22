package http

import (
	"net/http"
	"os"

	"singularity.com/pr4/services/tasks/internal/client/authgrpc"
	"singularity.com/pr4/services/tasks/internal/service"
	sharedlogger "singularity.com/pr4/shared/logger"
	"singularity.com/pr4/shared/metrics"
	"singularity.com/pr4/shared/middleware"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
)

func NewRouter(log *logrus.Logger) http.Handler {
	svc := service.NewTaskService()

	authAddr := os.Getenv("AUTH_GRPC_ADDR")
	if authAddr == "" {
		authAddr = "localhost:50051"
	}

	client, err := authgrpc.New(authAddr, log)
	if err != nil {
		serviceLog := sharedlogger.WithService(log, "tasks")
		serviceLog.WithFields(logrus.Fields{
			"component": "auth_client",
			"error":     err.Error(),
		}).Error("failed to create auth grpc client")
		os.Exit(1)
	}

	handler := NewHandler(svc, client, log)
	serviceLog := sharedlogger.WithService(log, "tasks")

	reg := prometheus.NewRegistry()
	httpMetrics := metrics.NewHTTPMetrics(reg)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/tasks", handler.Tasks)
	mux.HandleFunc("/v1/tasks/", handler.TaskByID)
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	return middleware.RequestID(
		middleware.Metrics(httpMetrics)(
			middleware.AccessLog(serviceLog)(mux),
		),
	)
}
