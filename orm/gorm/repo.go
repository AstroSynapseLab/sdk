// ToDo: Consider adding context to functions for better cancellation and time out support
package gorm

import (
	"fmt"

	"github.com/AstroSynapseLab/sdk/crud"
	"github.com/AstroSynapseLab/sdk/db"
	"gorm.io/gorm"
)

var _ crud.Repository[any] = (*Repository[any])(nil)

type Repository[T any] struct {
	DB             *gorm.DB
	deletedAtQuery string
}

func NewRepository[T any](database *db.Database) (*Repository[T], error) {
	db, err := Open(database)
	if err != nil {
		return nil, err
	}

	repository := &Repository[T]{
		DB:             db,
		deletedAtQuery: "%s.deleted_at IS NULL",
	}
	return repository, nil
}

func (repository *Repository[T]) Create(newRecord T) (*T, error) {
	err := repository.DB.Create(&newRecord).Error
	if err != nil {
		return nil, err
	}
	return &newRecord, nil
}

func (repository *Repository[T]) ReadAll() ([]T, error) {
	records := []T{}

	err := repository.DB.Find(&records).Error
	if err != nil {
		return nil, err
	}

	return records, nil
}

func (repository *Repository[T]) Read(ID uint) (*T, error) {
	var record T
	err := repository.DB.First(&record, ID).Error
	if err != nil {
		return nil, err
	}

	return &record, nil
}

func (repository *Repository[T]) Update(ID uint, updatedFields T) (*T, error) {
	if ID == 0 {
		return nil, fmt.Errorf("invalid ID provided")
	}

	var record T
	err := repository.DB.First(&record, ID).Error
	if err != nil {
		return nil, err
	}

	err = repository.DB.Model(&record).Where("id = ?", ID).Updates(updatedFields).Error
	if err != nil {
		return nil, err
	}

	return &record, nil
}

func (repository *Repository[T]) Delete(ID uint) error {
	if ID == 0 {
		return fmt.Errorf("invalid ID provided")
	}

	var record T
	err := repository.DB.First(&record, ID).Error
	if err != nil {
		return err
	}

	return repository.DB.Delete(&record).Error
}
