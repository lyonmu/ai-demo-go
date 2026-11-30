package v1

import (
	"github.com/gin-gonic/gin"
	apiv1 "github.com/lyonmu/kaguya/internal/api/v1"
)

type SkillRouter struct{}

func (SkillRouter) InitSkillRouter(group *gin.RouterGroup, api apiv1.ApiV1Group) {
	router := group.Group("v1/skills")
	router.GET("", api.SkillList)
	router.GET("/effective", api.SkillEffective)
	router.GET("/:id", api.SkillDetail)
	router.POST("", api.SkillCreate)
	router.PUT("/:id/state", api.SkillSetState)
	router.DELETE("/:id", api.SkillDelete)
}
