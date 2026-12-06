package admin

import (
	"errors"

	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type OpsLiveProductionVPSConfigurationHandler struct {
	configurationReader *service.LiveProductionVPSConfigurationReader
}

func NewOpsLiveProductionVPSConfigurationHandler(
	configurationReader *service.LiveProductionVPSConfigurationReader,
) *OpsLiveProductionVPSConfigurationHandler {
	return &OpsLiveProductionVPSConfigurationHandler{
		configurationReader: configurationReader,
	}
}

func (handler *OpsLiveProductionVPSConfigurationHandler) List(c *gin.Context) {
	if handler == nil || handler.configurationReader == nil {
		apierror.RespondInternalError(c, errors.New("production VPS configuration reader is not configured"))
		return
	}

	snapshot, err := handler.configurationReader.ReadProductionVPSConfiguration(c.Request.Context())
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	response.Success(c, snapshot)
}
