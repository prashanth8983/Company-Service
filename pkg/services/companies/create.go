package companies

import (
	"company-service/pkg/consts"
	"company-service/pkg/dto/common"
	"company-service/pkg/dto/company"
	m_company "company-service/pkg/models/company/m_company"
	"company-service/pkg/services/utils/exception"
	"errors"

	"github.com/gin-gonic/gin"
)

func Create(c *gin.Context) (interface{}, *common.ResponseError) {
	var req company.CreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	// Get user ID from context (set by auth middleware)
	userID := c.GetString("user_id")
	if userID == "" {
		return exception.ThrowCustom(consts.UnauthorizedException,
			errors.New("user not authenticated"), "", false)
	}

	userName := c.GetString("user_name")
	userEmail := c.GetString("user_email")

	// Create company
	comp := &m_company.Company{
		Name:        req.Name,
		Industry:    req.Industry,
		Website:     req.Website,
		Description: req.Description,
		LogoURL:     req.LogoURL,
		CreatedBy:   userID,
		Owner: m_company.Owner{
			UserID: userID,
			Name:   userName,
			Email:  userEmail,
		},
	}

	if err := m_company.Create(comp); err != nil {
		return exception.Throw(err)
	}

	return &company.CompanyDTO{
		ID:          comp.ID.Hex(),
		Name:        comp.Name,
		Industry:    comp.Industry,
		Website:     comp.Website,
		Description: comp.Description,
		LogoURL:     comp.LogoURL,
		CreatedBy:   comp.CreatedBy,
		CreatedAt:   comp.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   comp.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}
