// Package module implements the dashboard.Module contract on top of the module's services.
package module

import (
	"github.com/gin-gonic/gin"

	"databasus-backend/internal/lib/apierror"
	dashboardhttpapi "databasus-backend/internal/modules/dashboard/internal/httpapi"
)

type Deps struct {
	Handler *dashboardhttpapi.Handler
}

type Module struct {
	handler *dashboardhttpapi.Handler
}

func New(deps Deps) *Module {
	return &Module{handler: deps.Handler}
}

func (m *Module) RegisterRoutes(routes gin.IRouter, hooks *apierror.Hooks) {
	dashboardhttpapi.RegisterHandlersWithOptions(
		routes,
		dashboardhttpapi.NewStrictHandlerWithOptions(m.handler, nil, dashboardhttpapi.StrictGinServerOptions{
			RequestErrorHandlerFunc:  hooks.HandleRequestError,
			HandlerErrorFunc:         hooks.HandleHandlerError,
			ResponseErrorHandlerFunc: hooks.HandleResponseError,
		}),
		dashboardhttpapi.GinServerOptions{BaseURL: "", Middlewares: nil, ErrorHandler: hooks.HandleParameterError},
	)
}
