package handlers

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tenrok/filestore/remote"

	"application/internal/shara/models"
	"application/internal/shara/response"
)

// HandleUpload
func HandleUpload(prog models.Program) gin.HandlerFunc {
	cfg := prog.Config()
	httpFS := prog.HttpFS()
	localStorage := httpFS.LocalStorage()
	remoteStorage := httpFS.RemoteStorage()
	db := prog.DB()

	return func(gc *gin.Context) {
		// Ограничиваем размер загружаемого файла
		maxUploadSize := cfg.GetInt64("max_upload_size")
		gc.Request.Body = http.MaxBytesReader(gc.Writer, gc.Request.Body, maxUploadSize)

		// Парсируем данные
		if err := gc.Request.ParseMultipartForm(maxUploadSize); err != nil {
			response.Error(gc, http.StatusBadRequest, "Возникла ошибка при разборе multipart сообщения")
			return
		}

		// Открываем файл
		file, fileHeader, err := gc.Request.FormFile("file")
		if err != nil {
			response.Error(gc, http.StatusBadRequest, "Возникла ошибка при открытии файла")
			return
		}
		defer file.Close()

		// Сохраняем в локальное хранилище
		fileInfo, err := localStorage.Create(gc.Request.Context(), file)
		if err != nil {
			response.Error(gc, http.StatusBadRequest, "Возникла ошибка при сохранении файла в локальное файловое хранилище")
			return
		}

		// Загружаем в S3
		if remoteStorage != nil {
			exists, err := remoteStorage.IsExists(fileInfo.Name)
			if err != nil {
				response.Error(gc, http.StatusInternalServerError, "Возникла ошибка при проверке файла в S3")
				return
			}
			if !exists {
				// Перемещаемся на начало файла перед началом загрузки
				if _, err = file.Seek(0, io.SeekStart); err != nil {
					gc.AbortWithStatus(http.StatusInternalServerError)
					return
				}

				uploader := remoteStorage.Uploader()
				if err := uploader.Upload(fileInfo.Name, file, remote.WithContentType(fileInfo.Mimetype), remote.WithMetadata(remote.Metadata{
					"origName": fileHeader.Filename,
				})); err != nil {
					response.Error(gc, http.StatusInternalServerError, "Возникла ошибка при загрузке файла в S3")
					return
				}
			}
			// Удаляем временный файл после успешной загрузки в S3
			_ = localStorage.Remove(fileInfo.Name)
		}

		// Записываем в БД
		rec := models.Record{
			Name:     fileInfo.Name,
			OrigName: fileHeader.Filename,
			Size:     fileInfo.Size,
		}
		if result := db.Create(&rec); result.Error != nil {
			response.Error(gc, http.StatusInternalServerError, result.Error.Error())
			return
		}

		response.Success(gc, fmt.Sprintf("Successfully uploaded %q of size %d", rec.OrigName, rec.Size), response.Result{
			Link:     rec.Link,
			OrigName: rec.OrigName,
			Size:     rec.Size,
		})
	}
}
