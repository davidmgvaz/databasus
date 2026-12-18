// Package dashboard gives one view of what the other modules know about the databases and storages of a
// workspace and of the whole instance. It owns no tables.
package dashboard

import (
	"github.com/gin-gonic/gin"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/modules/backups"
	dashboardhttpapi "databasus-backend/internal/modules/dashboard/internal/httpapi"
	"databasus-backend/internal/modules/dashboard/internal/module"
	"databasus-backend/internal/modules/dashboard/internal/overview"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/healthcheck"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/workspaces"
)

type Module interface {
	RegisterRoutes(routes gin.IRouter, hooks *apierror.Hooks)
}

type Deps struct {
	Clock       clock.Source
	Workspaces  workspaces.Module
	Storages    storages.Module
	Databases   databases.Module
	Backups     backups.Module
	Healthcheck healthcheck.Module
}

func New(deps Deps) Module {
	overviewService := overview.NewService(overview.Deps{
		Clock:       deps.Clock,
		Workspaces:  deps.Workspaces,
		Storages:    deps.Storages,
		Databases:   deps.Databases,
		Backups:     deps.Backups,
		Healthcheck: deps.Healthcheck,
	})

	return module.New(module.Deps{
		Handler: dashboardhttpapi.NewHandler(dashboardhttpapi.Deps{Overview: overviewService}),
	})
}
