package router

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/karelmolina/go5/database"
	"github.com/karelmolina/go5/internal/utils"
	"github.com/karelmolina/go5/model"
)

type ApproveRequest struct {
	Approved bool `json:"approved" validate:"required"`
}

type UpdateRoleRequest struct {
	Role model.Role `json:"role" validate:"required,oneof=player admin"`
}

func ListUsersHandler(c fiber.Ctx) error {
	pagination := utils.GetPaginationParams(c)
	query := database.DB

	isApproved := c.Query("isApproved")
	if isApproved != "" {
		if isApproved == "true" {
			query = query.Where("is_approved = ?", true)
		} else if isApproved == "false" {
			query = query.Where("is_approved = ?", false)
		}
	}

	var total int64
	if err := query.Model(&model.User{}).Count(&total).Error; err != nil {
		return utils.SendError(c, "INTERNAL_ERROR", fiber.StatusInternalServerError)
	}

	var users []model.User
	if err := query.Limit(int(pagination.PerPage)).Offset(int(pagination.Offset)).Find(&users).Error; err != nil {
		return utils.SendError(c, "INTERNAL_ERROR", fiber.StatusInternalServerError)
	}

	return c.JSON(utils.BuildPaginatedResponse(users, pagination.Page, pagination.PerPage, total))
}

func ApproveUserHandler(c fiber.Ctx) error {
	var req ApproveRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.SendError(c, "VALIDATION_ERROR", fiber.StatusBadRequest)
	}

	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.SendError(c, "USER_NOT_FOUND", fiber.StatusNotFound)
	}

	var user model.User
	if err := database.DB.First(&user, "id = ?", userID).Error; err != nil {
		return utils.SendError(c, "USER_NOT_FOUND", fiber.StatusNotFound)
	}

	claims := c.Locals("claims").(*utils.Claims)

	if req.Approved {
		now := time.Now()
		user.IsApproved = true
		user.ApprovedAt = &now
		user.ApprovedBy = &claims.Sub
	} else {
		user.IsApproved = false
		user.ApprovedAt = nil
		user.ApprovedBy = nil
	}

	if err := database.DB.Save(&user).Error; err != nil {
		return utils.SendError(c, "INTERNAL_ERROR", fiber.StatusInternalServerError)
	}

	return c.JSON(user)
}

func UpdateUserRoleHandler(c fiber.Ctx) error {
	var req UpdateRoleRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.SendError(c, "VALIDATION_ERROR", fiber.StatusBadRequest)
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.SendError(c, "VALIDATION_ERROR", fiber.StatusBadRequest)
	}

	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.SendError(c, "USER_NOT_FOUND", fiber.StatusNotFound)
	}

	var user model.User
	if err := database.DB.First(&user, "id = ?", userID).Error; err != nil {
		return utils.SendError(c, "USER_NOT_FOUND", fiber.StatusNotFound)
	}

	user.Role = req.Role

	if err := database.DB.Save(&user).Error; err != nil {
		return utils.SendError(c, "INTERNAL_ERROR", fiber.StatusInternalServerError)
	}

	return c.JSON(user)
}
