package project

import (
	"github.com/JDarwind/go-framework/config"
	"github.com/JDarwind/go-framework/database"
	"github.com/JDarwind/go-framework/database_drivers/postgres"
	"github.com/JDarwind/go-framework/migration"
	"github.com/JDarwind/go-framework/types"
	"github.com/JDarwind/go-skeleton-starter/migrations"
)

// Config overrides the framework's server settings and adds the application's own values.
// It is called after .env is loaded; server fields left empty keep the framework defaults.
func Config() *types.Config {
	return &types.Config{
		ProjectConfig: &types.ProjectConfig{
			Server: types.Server{
				Port:   config.GetEnv("APP_PORT", "8081"),
				Prefix: "/",
			},
		},
		// Connected only when feature.Database is on (see features/).
		Databases: map[string]database.Connector{
			"default": postgres.FromEnv,
		},
		// Used by feature.Migration. Set Connection to migrate another entry of Databases.
		Migrations:         migration.Config{Source: migrations.FS},
		ApplicationConfigs: nil, // your custom values, e.g. a struct of your own
	}
}
