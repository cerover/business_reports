package businessreports

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *SettlementStaff) Read(a crud.CurrentUser, filter *SettlementStaff, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	day := ""
	if filter != nil {
		day = filter.IsoDate
	}
	return m.ListSettlementStaff(day)
}
