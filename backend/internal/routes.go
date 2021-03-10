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
		gSPMK.GET("pressure", a.spmk.GetPressure)
		gSPMK.POST("disconnect", a.spmk.Disconnect)
		gSPMK.GET("zero", a.spmk.SetZero)
		gSPMK.POST("unit", a.spmk.ChangeUnit)
	}

	gVPG := v1.Group("vpg")
	{
		gVPG.POST("check", a.vpg.CheckConnection)
		gVPG.GET("parameters", a.vpg.GetParameters)
		gVPG.POST("disconnect", a.vpg.Disconnect)
	}

	gAdditel := v1.Group("additel")
	{
		gAdditel.POST("check", a.additel.CheckConnection)
		gAdditel.GET("pressure", a.additel.GetPressure)
		gAdditel.GET("pressure/stable", a.additel.IsPressureStable)
		gAdditel.GET("pressure/system", a.additel.GetSystemPressure)
		gAdditel.POST("pressure", a.additel.SetPressure)
		gAdditel.GET("zero", a.additel.SetZero)
		gAdditel.POST("disconnect", a.additel.Disconnect)
		gAdditel.GET("reference/limits", a.additel.GetReferenceLimits)
	}

	gEK := v1.Group("ek")
	{
		gEK.POST("check", a.ek.CheckConnection)
		gEK.GET("measures", a.ek.GetMeasures)
		gEK.POST("disconnect", a.ek.Disconnect)
	}

	gRongta := v1.Group("rongta")
	{
		gRongta.POST("check", a.rongta.CheckConnection)
		gRongta.POST("disconnect", a.rongta.Disconnect)
		gRongta.POST("print", a.rongta.Print)
	}

	gSettings := v1.Group("settings")
	{
		gSettings.POST("save", a.settings.Save)
		gSettings.GET("load", a.settings.Load)
		gSettings.GET("ports", a.settings.AvailablePorts)
	}

	gProtocols := v1.Group("protocols")
	{
		gProtocols.POST("", a.protocols.GetAll)
		gProtocols.POST("save", a.protocols.Save)
		gProtocols.GET("autocompletes", a.protocols.Autocompletes)
		gProtocols.GET("counts", a.protocols.Counts)
		gProtocols.GET("excel/full/:id", a.protocols.ExcelFull)
		gProtocols.GET("find/:number", a.protocols.Find)
	}
	gData := v1.Group("data")
	{
		gData.GET("", a.data.GetAll)

		gData.POST("latest/:type", a.data.SaveLatest)
		gData.GET("latest/:type", a.data.GetLatest)

		gData.POST("devices", a.data.InsertDevices)
		gData.POST("sapphires", a.data.InsertSapphires)
		gData.POST("accuracies", a.data.InsertAccuracies)
		gData.POST("limits", a.data.InsertLimits)
		gData.POST("operators", a.data.InsertOperators)
		gData.POST("owners", a.data.InsertOwners)
		gData.POST("references", a.data.InsertReference)

		gData.PUT("devices", a.data.UpsertDevices)
		gData.PUT("sapphires", a.data.UpsertSapphires)
		gData.PUT("accuracies", a.data.UpsertAccuracies)
		gData.PUT("limits", a.data.UpsertLimits)
		gData.PUT("operators", a.data.UpsertOperators)
		gData.PUT("owners", a.data.UpsertOwners)
		gData.PUT("references", a.data.UpsertReference)

		gData.DELETE("devices/:id", a.data.DeleteDevices)
		gData.DELETE("sapphires/:id", a.data.DeleteDevices)
		gData.DELETE("accuracies/:id", a.data.DeleteAccuracies)
		gData.DELETE("limits/:id", a.data.DeleteLimits)
		gData.DELETE("operators/:id", a.data.DeleteOperators)
		gData.DELETE("owners/:id", a.data.DeleteOwners)
		gData.DELETE("references/:id", a.data.DeleteReference)
	}
}
