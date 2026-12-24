package repository

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	adminKey string,
	files *FileStore,
	packs *PackStore,
) *gin.Engine {
	router := gin.New()

	router.Use(
		requestLogger(),
		gin.Recovery(),
	)

	api := router.Group("/api/v1")

	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	api.GET("/files/:sha256", files.download)
	api.HEAD("/files/:sha256", files.download)

	api.GET("/packs", packs.catalog)
	api.GET("/packs/:id/manifest", packs.latest)
	api.GET("/packs/:id/releases/:version/manifest", packs.release)

	admin := api.Group("/admin")

	admin.Use(requireAdmin(adminKey))

	admin.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "authorized",
		})
	})

	admin.PUT("/files/:sha256", files.upload)
	admin.PUT("/packs/:id/manifest", packs.publish)
	admin.DELETE("/packs/:id", packs.delete)
	admin.GET("/packs/:id/version-floor", func(c *gin.Context) {
		v, err := packs.VersionFloor(c.Param("id"))
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.JSON(http.StatusOK, gin.H{"version": v})
	})

	return router
}
