package routes

import (
	"fmt"
	"net/http"

	"storage/app/modules"

	"github.com/gin-gonic/gin"
)

func WarpH(router *gin.RouterGroup, prefix string, handler http.Handler) {
	router.Any(fmt.Sprintf("%s/*w", prefix), gin.WrapH(http.StripPrefix(fmt.Sprintf("%s%s", router.BasePath(), prefix), handler)))
}

func api(r *gin.RouterGroup, mod *modules.Modules) {
	r.GET("/example/:id", mod.Example.Ctl.Get)
	r.GET("/example-http", mod.Example.Ctl.GetHttpReq)
	r.POST("/example", mod.Example.Ctl.Create)
}

func apiStorage(r *gin.RouterGroup, mod *modules.Modules) {
	storages := r.Group("/storages", mod.Storage.Ctl.RequireAPIKey)
	storages.POST("/upload", mod.Storage.Ctl.Upload)
	storages.GET("/:id/presign", mod.Storage.Ctl.Presign)
}
