package repository

import (
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/gin-gonic/gin"
)

const maxManifestSize int64 = 16 << 20

func (s *PackStore) publish(c *gin.Context) {
	body := http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxManifestSize,
	)
	defer body.Close()

	var manifest pack.Manifest

	if err := json.UnmarshalRead(body, &manifest); err != nil {
		var limitErr *http.MaxBytesError

		if errors.As(err, &limitErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "manifest is too large",
			})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid manifest json",
		})
		return
	}

	if c.Param("id") != manifest.Metadata.ID {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "pack id mismatch",
		})
		return
	}

	if err := s.Publish(manifest); err != nil {
		switch {
		case errors.Is(err, ErrInvalidManifest):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, ErrFileUnavailable),
			errors.Is(err, ErrVersionConflict):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		default:
			slog.Error("publish pack failed", "error", err)

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "publication failed",
			})
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "published",
		"id":      manifest.Metadata.ID,
		"version": manifest.Metadata.Version,
	})
}

func (s *PackStore) latest(c *gin.Context) {
	manifest, err := s.Latest(c.Param("id"))

	respondManifest(c, manifest, err)
}

func (s *PackStore) release(c *gin.Context) {
	manifest, err := s.Release(
		c.Param("id"),
		c.Param("version"),
	)

	respondManifest(c, manifest, err)
}

func respondManifest(
	c *gin.Context,
	manifest pack.Manifest,
	err error,
) {
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidPackID),
			errors.Is(err, ErrInvalidVersion):
			c.Status(http.StatusBadRequest)

		case errors.Is(err, os.ErrNotExist):
			c.Status(http.StatusNotFound)

		default:
			slog.Error("get manifest failed", "error", err)
			c.Status(http.StatusInternalServerError)
		}

		return
	}

	c.JSON(http.StatusOK, manifest)
}

func (s *PackStore) catalog(c *gin.Context) {
	entries, err := s.List()
	if err != nil {
		slog.Error("list packs failed", "error", err)

		c.Status(http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, entries)
}

func (s *PackStore) delete(c *gin.Context) {
	err := s.Delete(c.Param("id"), c.Query("version"))
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrInvalidPackID), errors.Is(err, ErrInvalidVersion):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, os.ErrNotExist):
		c.Status(http.StatusNotFound)
	case errors.Is(err, ErrPublicationChanged):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		slog.Error("delete pack failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "deletion failed"})
	}
}
