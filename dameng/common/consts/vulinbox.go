package consts

import (
	"github.com/yaklang/gorm"
	"github.com/yaklang/yaklang/common/schema"
	"github.com/yaklang/yaklang/common/utils/damenggorm"
)

// CreateVulinboxDatabase creates the VulinBox database.
// Modified from SQLiteExtend to DM8 so the SQL-injection range runs on local Dameng.
func CreateVulinboxDatabase(dsn string) (*gorm.DB, error) {
	db, err := createAndConfigDatabase(dsn, damenggorm.Dialect)
	if err != nil {
		return nil, err
	}
	schema.AutoMigrate(db, schema.KEY_SCHEMA_VULINBOX_DATABASE)
	return db, nil
}
