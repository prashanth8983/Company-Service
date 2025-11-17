package companies

import (
	"company-service/pkg/consts"
	"company-service/pkg/dto/common"
	"company-service/pkg/dto/company"
	m_company "company-service/pkg/models/company/m_company"
	"company-service/pkg/services/utils/exception"
	"errors"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Get(c *gin.Context) (interface{}, *common.ResponseError) {
	id := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	comp, err := m_company.Get(objID)
	if err != nil {
		return exception.ThrowCustom(consts.NotFoundException,
			errors.New("company not found"), "", false)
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

func List(c *gin.Context) (interface{}, *common.ResponseError) {
	var pagination common.Pagination
	if err := c.ShouldBindQuery(&pagination); err != nil {
		pagination.Page = 1
		pagination.Size = 10
	}

	offset := (pagination.Page - 1) * pagination.Size
	companies, err := m_company.List(nil, pagination.Size, offset)
	if err != nil {
		return exception.Throw(err)
	}

	total, _ := m_company.Count(nil)

	var result []company.CompanyDTO
	for _, comp := range companies {
		result = append(result, company.CompanyDTO{
			ID:          comp.ID.Hex(),
			Name:        comp.Name,
			Industry:    comp.Industry,
			Website:     comp.Website,
			Description: comp.Description,
			LogoURL:     comp.LogoURL,
			CreatedBy:   comp.CreatedBy,
			CreatedAt:   comp.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:   comp.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	return gin.H{
		"data":       result,
		"pagination": common.CalcPagination(pagination.Page, pagination.Size, total),
	}, nil
}

func Update(c *gin.Context) (interface{}, *common.ResponseError) {
	id := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	var req company.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	userID := c.GetString("user_id")
	isOwner, err := m_company.IsOwner(objID, userID)
	if err != nil || !isOwner {
		return exception.ThrowCustom(consts.UnauthorizedException,
			errors.New("only company owner can update"), "", false)
	}

	update := bson.M{}
	if req.Name != "" {
		update["name"] = req.Name
	}
	if req.Industry != "" {
		update["industry"] = req.Industry
	}
	if req.Website != "" {
		update["website"] = req.Website
	}
	if req.Description != "" {
		update["description"] = req.Description
	}
	if req.LogoURL != "" {
		update["logo_url"] = req.LogoURL
	}

	if err := m_company.Update(objID, update); err != nil {
		return exception.Throw(err)
	}

	return gin.H{"message": "Company updated successfully"}, nil
}

func Delete(c *gin.Context) (interface{}, *common.ResponseError) {
	id := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return exception.ThrowCustom(consts.ValidationException, err, "", false)
	}

	userID := c.GetString("user_id")
	isOwner, err := m_company.IsOwner(objID, userID)
	if err != nil || !isOwner {
		return exception.ThrowCustom(consts.UnauthorizedException,
			errors.New("only company owner can delete"), "", false)
	}

	if err := m_company.Delete(objID); err != nil {
		return exception.Throw(err)
	}

	return gin.H{"message": "Company deleted successfully"}, nil
}

func MyCompanies(c *gin.Context) (interface{}, *common.ResponseError) {
	userID := c.GetString("user_id")

	companies, err := m_company.GetByUserID(userID)
	if err != nil {
		return exception.Throw(err)
	}

	var result []company.CompanyDTO
	for _, comp := range companies {
		result = append(result, company.CompanyDTO{
			ID:          comp.ID.Hex(),
			Name:        comp.Name,
			Industry:    comp.Industry,
			Website:     comp.Website,
			Description: comp.Description,
			LogoURL:     comp.LogoURL,
			CreatedBy:   comp.CreatedBy,
			CreatedAt:   comp.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:   comp.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	return result, nil
}
