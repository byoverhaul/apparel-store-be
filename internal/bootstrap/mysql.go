package bootstrap

import (
	mysqladapter "github.com/byoverhaul/golang-clean-architecture/internal/adapter/mysql"
	"gorm.io/gorm"
)

func mysqlRepository(db *gorm.DB) *mysqladapter.UserRepository {
	return mysqladapter.NewUserRepository(db)
}
