package config

import (
	"context"
	"os"
	"time"

	"github.com/regiewby/digibank/application-service/internal/repository"
	"github.com/regiewby/digibank/application-service/internal/server/config"
	"github.com/regiewby/digibank/application-service/internal/temporal"
	"github.com/regiewby/digibank/application-service/internal/temporal/activity"
	"github.com/regiewby/digibank/application-service/internal/temporal/workflow"
	"github.com/regiewby/digibank/common/slog"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

const (
	temporalLogTag          = "config.temporal"
	defaultTemporalHost     = "127.0.0.1:7233"
	defaultTemporalNS       = "default"
	defaultTemporalQueue    = "application-onboarding-queue"
	defaultDraftExpiryHours = 48
	defaultExpireDraftCron  = "0 * * * *"
)

func NewTemporalClient(appConfig *config.AppConfig) client.Client {
	if appConfig != nil && !appConfig.Temporal.Enabled {
		slog.Default().Info(temporalLogTag, "Temporal is disabled")
		return nil
	}

	hostPort := defaultTemporalHost
	namespace := defaultTemporalNS
	if appConfig != nil {
		if appConfig.Temporal.HostPort != "" {
			hostPort = appConfig.Temporal.HostPort
		}
		if appConfig.Temporal.Namespace != "" {
			namespace = appConfig.Temporal.Namespace
		}
	}

	c, err := client.Dial(client.Options{
		HostPort:  hostPort,
		Namespace: namespace,
	})
	if err != nil {
		slog.Default().Error(temporalLogTag, "failed to connect to Temporal server",
			slog.String("host_port", hostPort),
			slog.String("namespace", namespace),
			slog.Err(err),
		)
		os.Exit(1)
	}

	slog.Default().Info(temporalLogTag, "Temporal client initialized",
		slog.String("host_port", hostPort),
		slog.String("namespace", namespace),
	)
	return c
}

func StartTemporalWorker(
	c client.Client,
	appConfig *config.AppConfig,
	appRepo repository.ApplicationRepository,
	wfClient temporal.WorkflowClient,
) worker.Worker {
	if c == nil {
		return nil
	}

	taskQueue := TemporalTaskQueue(appConfig)
	w := worker.New(c, taskQueue, worker.Options{})

	act := activity.NewApplicationActivity(appRepo, wfClient)
	w.RegisterWorkflow(workflow.ApplicationOnboardingWorkflow)
	w.RegisterWorkflow(workflow.ExpireDraftApplicationsWorkflow)
	w.RegisterActivity(act)

	if err := w.Start(); err != nil {
		slog.Default().Error(temporalLogTag, "failed to start Temporal worker",
			slog.String("task_queue", taskQueue),
			slog.Err(err),
		)
		os.Exit(1)
	}

	cronExpr := TemporalExpireDraftCron(appConfig)
	expiryDuration := TemporalDraftExpiryDuration(appConfig)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := wfClient.EnsureExpireDraftCronWorkflow(ctx, cronExpr, expiryDuration); err != nil {
		slog.Default().Error(temporalLogTag, "failed to ensure expire draft cron workflow",
			slog.String("cron_schedule", cronExpr),
			slog.Err(err),
		)
	} else {
		slog.Default().Info(temporalLogTag, "Expire draft cron workflow active",
			slog.String("workflow_id", temporal.ExpireDraftCronWorkflowID),
			slog.String("cron_schedule", cronExpr),
			slog.String("expiry_duration", expiryDuration.String()),
		)
	}

	slog.Default().Info(temporalLogTag, "Temporal worker started", slog.String("task_queue", taskQueue))
	return w
}

func TemporalTaskQueue(appConfig *config.AppConfig) string {
	if appConfig != nil && appConfig.Temporal.TaskQueue != "" {
		return appConfig.Temporal.TaskQueue
	}
	return defaultTemporalQueue
}

func TemporalDraftExpiryDuration(appConfig *config.AppConfig) time.Duration {
	if appConfig != nil && appConfig.Temporal.DraftExpiryHours > 0 {
		return time.Duration(appConfig.Temporal.DraftExpiryHours) * time.Hour
	}
	return defaultDraftExpiryHours * time.Hour
}

func TemporalExpireDraftCron(appConfig *config.AppConfig) string {
	if appConfig != nil && appConfig.Temporal.ExpireDraftCron != "" {
		return appConfig.Temporal.ExpireDraftCron
	}
	return defaultExpireDraftCron
}
