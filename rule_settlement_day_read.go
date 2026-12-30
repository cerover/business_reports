package businessreports

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *SettlementDay) Read(a crud.CurrentUser, filter *SettlementDay, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	return m.ListSettlementDays()
}
