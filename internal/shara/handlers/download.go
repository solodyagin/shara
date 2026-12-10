package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"application/internal/shara/models"
	"application/internal/shara/response"
)

// HandleDownload
func HandleDownload(prog models.Program) gin.HandlerFunc {
	db := prog.DB()
	httpFS := prog.HttpFS()

	return func(gc *gin.Context) {
		link := gc.Param("link")
		if link == "" {
			response.Error(gc, http.StatusBadRequest, "Неправильная ссылка")
			return
		}

		var rec models.Record
		if err := db.Where("link = @link", sql.Named("link", link)).First(&rec).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.Error(gc, http.StatusNotFound, "Файл не найден")
				return
			}

			response.Error(gc, http.StatusInternalServerError, err.Error())
			return
		}

		gc.FileFromFS(rec.Name, httpFS)
	}
}
