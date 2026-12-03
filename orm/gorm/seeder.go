package gorm

import (
	"errors"
	"fmt"

	"github.com/AstroSynapseLab/sdk/db"
	"gorm.io/gorm"
)

var _ db.ORMSeeder = (*GormSeeder)(nil)

type GormSeeder struct {
	db      *gorm.DB
	seeders []db.ModelSeeder
}

func NewGormSeeder(database *db.Database) (*GormSeeder, error) {
	db, err := Open(database)
	if err != nil {
		return nil, err
	}

	return &GormSeeder{
		db: db,
	}, nil
}

func (seeder *GormSeeder) AddSeeder(seeders ...db.ModelSeeder) db.ORMSeeder {
	seeder.seeders = append(seeder.seeders, seeders...)
	return seeder
}

func (seeder *GormSeeder) Run() error {
	for _, modelSeeder := range seeder.seeders {
		for _, action := range modelSeeder.SeedModel(seeder.db) {
			result := seeder.db.Where("seeder_name = ?", action.ID).First(&DBSeeder{})

			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				if err := action.Execute(seeder.db); err != nil {
					return fmt.Errorf("orm/gorm: seed %q: %w", action.ID, err)
				}

				if result := seeder.db.Create(&DBSeeder{SeederName: action.ID}); result.Error != nil {
					return fmt.Errorf("orm/gorm: record seed %q: %w", action.ID, result.Error)
				}
			}
		}
	}
	return nil
}
