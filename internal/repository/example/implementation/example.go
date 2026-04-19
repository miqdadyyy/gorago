package implementation

import (
	"gorm.io/gorm"

	"github.com/Aincrads/go-project-template/internal/repository/example"
)

type ExampleRepository struct {
	db *gorm.DB
}

func NewExampleRepository() example.ExampleRepositoryInterface {
	return &ExampleRepository{
		db: nil,
	}
}
