package implementation

import (
	"gorm.io/gorm"

	"github.com/miqdadyyy/gorago/internal/repository/example"
)

type ExampleRepository struct {
	db *gorm.DB
}

func NewExampleRepository() example.ExampleRepositoryInterface {
	return &ExampleRepository{
		db: nil,
	}
}
