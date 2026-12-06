package admin

import (
	"errors"
	"strings"

	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type OpsLiveDomainConfigurationHandler struct {
	configurationReader *service.LiveDomainConfigurationReader
}

func NewOpsLiveDomainConfigurationHandler(
	configurationReader *service.LiveDomainConfigurationReader,
) *OpsLiveDomainConfigurationHandler {
	return &OpsLiveDomainConfigurationHandler{
		configurationReader: configurationReader,
	}
}

func (handler *OpsLiveDomainConfigurationHandler) List(c *gin.Context) {
	if handler == nil || handler.configurationReader == nil {
		apierror.RespondInternalError(c, errors.New("live domain configuration reader is not configured"))
		return
	}

	snapshot, err := handler.configurationReader.ReadLiveDomainConfiguration(
		c.Request.Context(),
		strings.TrimSpace(c.Query("environment")),
	)
	if err != nil {
		apierror.RespondInternalError(c, err)
		return
	}
	response.Success(c, snapshot)
}
