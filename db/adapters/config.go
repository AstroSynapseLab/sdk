package adapters

import (
	"errors"
	"fmt"

	"github.com/AstroSynapseLab/sdk/db"
)

// requireFields checks the fields needed to build a DSN when none is given.
func requireFields(driver string, config *db.DBConfig) error {
	if config.DSN != "" {
		return nil
	}
	var missing []error
	if config.DBName == "" {
		missing = append(missing, fmt.Errorf("%s: missing DBName (required when DSN is empty)", driver))
	}
	if config.DBUser == "" {
		missing = append(missing, fmt.Errorf("%s: missing DBUser (required when DSN is empty)", driver))
	}
	if config.DBHost == "" {
		missing = append(missing, fmt.Errorf("%s: missing DBHost (required when DSN is empty)", driver))
	}
	return errors.Join(missing...)
}
