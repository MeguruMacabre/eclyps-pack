package repository

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

const maxFileSize int64 = 4 << 30

func (s *FileStore) upload(c *gin.Context) {
	checksum := c.Param("sha256")

	body := http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxFileSize,
	)
	defer body.Close()

	size, err := s.Put(checksum, body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.Is(err, ErrInvalidChecksum):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, ErrChecksumMismatch):
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": err.Error(),
			})

		case errors.As(err, &maxBytesErr):
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "file is too large",
			})

		default:
			slog.Error("file upload failed", "error", err)

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "upload failed",
			})
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sha256": checksum,
		"size":   size,
	})
}

func (s *FileStore) download(c *gin.Context) {
	checksum := c.Param("sha256")

	file, err := s.Open(checksum)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidChecksum):
			c.Status(http.StatusBadRequest)

		case errors.Is(err, os.ErrNotExist):
			c.Status(http.StatusNotFound)

		default:
			slog.Error("open file failed", "error", err)
			c.Status(http.StatusInternalServerError)
		}

		return
	}

	defer file.Close()

	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		c.Status(http.StatusInternalServerError)
		return
	}

	c.Header("Content-Type", "application/octet-stream")
	c.Header("ETag", `"`+checksum+`"`)

	http.ServeContent(
		c.Writer,
		c.Request,
		checksum,
		info.ModTime(),
		file,
	)
}
