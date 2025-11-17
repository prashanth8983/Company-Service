package stats

import (
	"company-service/pkg/dto/common"
	"github.com/gin-gonic/gin"
)

func Route(route *gin.Engine) {
	stats := route.Group("/stats/v1")
	{
		stats.GET("/:companyId", wrap(Get))
	}
}

func wrap(f func(c *gin.Context) (interface{}, *common.ResponseError)) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Not implemented yet"})
	}
}

func Get(c *gin.Context) (interface{}, *common.ResponseError) {
	return gin.H{"message": "Company stats"}, nil
}
