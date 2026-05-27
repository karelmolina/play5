package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/karelmolina/go5/database"
	"github.com/karelmolina/go5/internal/utils"
	"github.com/karelmolina/go5/model"
)

func GetMeHandler(c fiber.Ctx) error {
	claims := c.Locals("claims").(*utils.Claims)

	var user model.User
	if err := database.DB.First(&user, "id = ?", claims.Sub).Error; err != nil {
		return utils.SendError(c, "USER_NOT_FOUND", fiber.StatusNotFound)
	}

	return c.JSON(user)
}

type UpdateMeRequest struct {
	FullName          string           `json:"fullName" validate:"omitempty,max=100"`
	Nickname          string           `json:"nickname" validate:"omitempty,max=50"`
	Phone             string           `json:"phone" validate:"omitempty,max=20"`
	Positions         []model.Position `json:"positions"`
	PreferredLanguage string           `json:"preferredLanguage" validate:"omitempty,oneof=en es"`
}

func UpdateMeHandler(c fiber.Ctx) error {
	var req UpdateMeRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.SendError(c, "VALIDATION_ERROR", fiber.StatusBadRequest)
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.SendError(c, "VALIDATION_ERROR", fiber.StatusBadRequest)
	}

	if req.Positions != nil {
		count := len(req.Positions)
		if count < 1 || count > 2 {
			return utils.SendError(c, "VALIDATION_ERROR", fiber.StatusBadRequest)
		}
	}

	claims := c.Locals("claims").(*utils.Claims)

	var user model.User
	if err := database.DB.First(&user, "id = ?", claims.Sub).Error; err != nil {
		return utils.SendError(c, "USER_NOT_FOUND", fiber.StatusNotFound)
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Positions != nil {
		user.Positions = req.Positions
	}
	if req.PreferredLanguage != "" {
		user.PreferredLanguage = req.PreferredLanguage
	}

	if err := database.DB.Save(&user).Error; err != nil {
		return utils.SendError(c, "INTERNAL_ERROR", fiber.StatusInternalServerError)
	}

	return c.JSON(user)
}
