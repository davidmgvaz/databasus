package httpapi

import (
	"context"

	"databasus-backend/internal/modules/dashboard/internal/overview"
	"databasus-backend/internal/modules/users"
)

var _ StrictServerInterface = (*Handler)(nil)

type Deps struct {
	Overview *overview.Service
}

type Handler struct {
	overview *overview.Service
}

func NewHandler(deps Deps) *Handler {
	return &Handler{overview: deps.Overview}
}

func (h *Handler) GetWorkspaceDashboard(
	ctx context.Context,
	request GetWorkspaceDashboardRequestObject,
) (GetWorkspaceDashboardResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, errNoActor
	}

	dashboard, err := h.overview.GetWorkspaceDashboard(ctx, actor, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	return GetWorkspaceDashboard200JSONResponse(fromWorkspaceDashboard(dashboard)), nil
}

func (h *Handler) GetDashboardStorages(
	ctx context.Context,
	request GetDashboardStoragesRequestObject,
) (GetDashboardStoragesResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, errNoActor
	}

	workspaceStorages, err := h.overview.GetWorkspaceStorages(ctx, actor, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	return GetDashboardStorages200JSONResponse(fromWorkspaceStorages(workspaceStorages)), nil
}

func (h *Handler) GetInstallationTotals(
	ctx context.Context,
	_ GetInstallationTotalsRequestObject,
) (GetInstallationTotalsResponseObject, error) {
	totals, err := h.overview.GetInstallationTotals(ctx)
	if err != nil {
		return nil, err
	}

	return GetInstallationTotals200JSONResponse(fromTotals(totals)), nil
}

func (h *Handler) GetInstallationStorageTotals(
	ctx context.Context,
	_ GetInstallationStorageTotalsRequestObject,
) (GetInstallationStorageTotalsResponseObject, error) {
	freeSpaceBytes, err := h.overview.GetInstallationFreeSpace(ctx)
	if err != nil {
		return nil, err
	}

	return GetInstallationStorageTotals200JSONResponse{FreeSpaceBytes: freeSpaceBytes}, nil
}
