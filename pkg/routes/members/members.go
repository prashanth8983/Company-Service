package members

import (
	"company-service/pkg/dto/common"
	"github.com/gin-gonic/gin"
)

func Route(route *gin.Engine) {
	members := route.Group("/members/v1")
	{
		members.POST("/:companyId/invite", wrap(Invite))
		members.GET("/:companyId/list", wrap(List))
		members.DELETE("/:companyId/:email", wrap(Remove))
	}
}

func wrap(f func(c *gin.Context) (interface{}, *common.ResponseError)) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Same wrap logic as companies
		c.JSON(200, gin.H{"message": "Not implemented yet"})
	}
}

func Invite(c *gin.Context) (interface{}, *common.ResponseError) {
	return gin.H{"message": "Invite member"}, nil
}

func List(c *gin.Context) (interface{}, *common.ResponseError) {
	return gin.H{"message": "List members"}, nil
}

func Remove(c *gin.Context) (interface{}, *common.ResponseError) {
	return gin.H{"message": "Remove member"}, nil
}
