package businessreports

import (
	"webtyp.com/fmt"
	"webtyp.com/model"
)

// Errores tipados del módulo (claves en inglés traducidas vía lang.json).
const (
	ErrUnknownReport     model.NotFound = "report not found"
	ErrSourceUnavailable model.Invalid  = "report data source is not connected"
	ErrInvalidPeriod     model.Invalid  = "report period is not valid"
	ErrInvalidTarget     model.Invalid  = "report target must be greater than zero"
	ErrDuplicateSetting  model.Conflict = "report setting already exists"
)

var (
	errMissingIDs    = fmt.Err("business_reports: Deps.IDs is required")
	errMissingTenant = fmt.Err("business_reports: Deps.TenantID is required")
	errMissingZone   = fmt.Err("business_reports: Deps.Zone is required")
)
