package migrate

import (
	businessreports "github.com/cerover/business_reports"
	"webtyp.com/ddl"
)

// Migrate crea o sincroniza las tablas propias del módulo business_reports en orden de dependencias.
//
// Ejemplo: err := migrate.Migrate(conn, compiler)
func Migrate(conn ddl.Execer, c ddl.Compiler) error {
	return ddl.New(conn, c).Sync(
		&businessreports.ReportSetting{},
		&businessreports.ReportSnapshot{},
	)
}
