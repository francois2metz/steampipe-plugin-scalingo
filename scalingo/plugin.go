package scalingo

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
)

func Plugin(ctx context.Context) *plugin.Plugin {
	p := &plugin.Plugin{
		Name:             "steampipe-plugin-scalingo",
		DefaultTransform: transform.FromGo().NullIfZero(),
		DefaultIgnoreConfig: &plugin.IgnoreConfig{
			ShouldIgnoreErrorFunc: isNotFoundError,
		},
		DefaultRetryConfig: &plugin.RetryConfig{
			ShouldRetryErrorFunc: shouldRetryError,
			MaxAttempts:          5,
			BackoffAlgorithm:     "Exponential",
			RetryInterval:        1000,
			CappedDuration:       30000,
		},
		ConnectionConfigSchema: &plugin.ConnectionConfigSchema{
			NewInstance: ConfigInstance,
			Schema:      ConfigSchema,
		},
		TableMap: map[string]*plugin.Table{
			"scalingo_addon":                 tableScalingoAddon(),
			"scalingo_alert":                 tableScalingoAlert(),
			"scalingo_app":                   tableScalingoApp(),
			"scalingo_app_event":             tableScalingoAppEvent(),
			"scalingo_autoscaler":            tableScalingoAutoscaler(),
			"scalingo_collaborator":          tableScalingoCollaborator(),
			"scalingo_container":             tableScalingoContainer(),
			"scalingo_container_type":        tableScalingoContainerType(),
			"scalingo_cron":                  tableScalingoCron(),
			"scalingo_database":              tableScalingoDatabase(),
			"scalingo_database_backup":       tableScalingoDatabaseBackup(),
			"scalingo_database_maintenance":  tableScalingoDatabaseMaintenance(),
			"scalingo_database_type_version": tableScalingoDatabaseTypeVersion(),
			"scalingo_database_user":         tableScalingoDatabaseUser(),
			"scalingo_deployment":            tableScalingoDeployment(),
			"scalingo_domain":                tableScalingoDomain(),
			"scalingo_environment":           tableScalingoEnvironment(),
			"scalingo_event_type":            tableScalingoEventType(),
			"scalingo_invoice":               tableScalingoInvoice(),
			"scalingo_key":                   tableScalingoKey(),
			"scalingo_log_drain":             tableScalingoLogDrain(),
			"scalingo_log_drain_addon":       tableScalingoLogDrainAddon(),
			"scalingo_notification_platform": tableScalingoNotificationPlatform(),
			"scalingo_notifier":              tableScalingoNotifier(),
			"scalingo_project":               tableScalingoProject(),
			"scalingo_region":                tableScalingoRegion(),
			"scalingo_scm_integration":       tableScalingoScmIntegration(),
			"scalingo_scm_repo_link":         tableScalingoScmRepoLink(),
			"scalingo_stack":                 tableScalingoStack(),
			"scalingo_token":                 tableScalingoToken(),
			"scalingo_user_event":            tableScalingoUserEvent(),
			"scalingo_user_scm_repo_link":    tableScalingoUserScmRepoLink(),
		},
	}
	return p
}
