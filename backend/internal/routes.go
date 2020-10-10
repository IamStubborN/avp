package internal

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func (a *API) routes(router *gin.Engine) {
	router.Use(cors.Default())

	router.NoRoute(func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotFound)
	})

	// protect group with auth
	v1 := router.Group("api/v1")
	v1.GET("status", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"version": "1.0"})
	})

	gSPMK := v1.Group("spmk")
	{
		gSPMK.POST("check", a.spmk.CheckConnection)
		gSPMK.GET("ports", a.spmk.AvailablePorts)
		gSPMK.GET("pressure", a.spmk.GetPressure)
		gSPMK.GET("disconnect", a.spmk.Disconnect)
		gSPMK.GET("zero", a.spmk.SetZero)
		gSPMK.POST("unit", a.spmk.ChangeUnit)
	}

	gSettings := v1.Group("settings")
	gSettingsSPMK := gSettings.Group("spmk")
	{
		gSettingsSPMK.GET("load", a.settings.Load)
		gSettingsSPMK.POST("save", a.settings.Save)
	}

	gData := v1.Group("data")
	{
		gData.GET("", a.data.GetAll)
	}

}
