package companies

import (
	"company-service/pkg/consts"
	"company-service/pkg/dto/common"
	services "company-service/pkg/services/companies"
	"company-service/pkg/services/utils/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Route(route *gin.Engine) {
	companies := route.Group("/companies/v1")
	{
		companies.POST("/create", wrap(services.Create))
		companies.GET("/list", wrap(services.List))
		companies.GET("/:id", wrap(services.Get))
		companies.PATCH("/:id", wrap(services.Update))
		companies.DELETE("/:id", wrap(services.Delete))
		companies.GET("/my-companies", wrap(services.MyCompanies))
	}
}

func wrap(f func(c *gin.Context) (interface{}, *common.ResponseError)) gin.HandlerFunc {
	return func(c *gin.Context) {
		lg := logger.Logger(logger.WithCorrelationId(c))
		resp, err := f(c)

		if err != nil {
			lg.Error(err.Exception.Error(),
				zap.String("exceptionName", err.ExceptionName),
				zap.String("sessionId", err.SessionId),
				zap.Bool("updateStatus", err.UpdateStatus),
				zap.Stack("stack"))

			message := consts.DEFAULT
			errCode := consts.ERROR_SERVER
			httpCode := http.StatusInternalServerError

			switch err.ExceptionName {
			case consts.ValidationException:
				message = consts.VALIDATION_FAILED
				errCode = consts.ERROR_VALIDATION
				httpCode = http.StatusBadRequest
			case consts.UnauthorizedException:
				message = consts.UNAUTHORIZED
				errCode = consts.ERROR_UNAUTHORIZED
				httpCode = http.StatusUnauthorized
			case consts.NotFoundException:
				message = consts.NOT_FOUND
				errCode = consts.ERROR_NOT_FOUND
				httpCode = http.StatusNotFound
			default:
				message = consts.DEFAULT
				errCode = consts.ERROR_SERVER
				httpCode = http.StatusInternalServerError
			}

			c.JSON(httpCode, common.HttpErrorResponse{
				Error: errCode,
				Status: common.StatusResponse{
					Msg:   message,
					Error: true,
				},
			})
		} else {
			c.JSON(http.StatusOK, common.HttpResponse{
				Payload: resp,
				Status: common.StatusResponse{
					Msg:   "",
					Error: false,
				},
			})
		}
	}
}
