package sqlite

import (
	"errors"

	"gorm.io/gorm"
	"modernc.org/sqlite"
)

// The error codes to map sqlite errors to gorm errors, here is a reference about error codes for sqlite https://www.sqlite.org/rescode.html.
var errCodes = map[int]error{
	1555: gorm.ErrDuplicatedKey,
	2067: gorm.ErrDuplicatedKey,
	787:  gorm.ErrForeignKeyViolated,
}

// ErrMessage was the intermediate shape the extended result code used to be
// decoded into.
//
// Deprecated: Translate reads the extended result code from sqlite.Error
// directly and no longer decodes errors through JSON. This type is retained so
// that code referring to it keeps compiling.
type ErrMessage struct {
	Code         int `json:"Code"`
	ExtendedCode int `json:"ExtendedCode"`
	SystemErrno  int `json:"SystemErrno"`
}

// Translate maps SQLite constraint errors to GORM errors.
func (dialector Dialector) Translate(err error) error {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) && sqliteErr != nil {
		if translated, ok := errCodes[sqliteErr.Code()]; ok {
			return translated
		}
	}
	return err
}
