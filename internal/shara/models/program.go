package models

import (
	"github.com/spf13/viper"
	"github.com/tenrok/filestore"
	"gorm.io/gorm"
)

type Program interface {
	Config() *viper.Viper
	DB() *gorm.DB
	HttpFS() *filestore.HttpFS
}
