package businessreports

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *ReportCatalog) Read(a crud.CurrentUser, filter *ReportCatalog, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	return m.ListCatalog(filter != nil && filter.IncludeHidden)
}
