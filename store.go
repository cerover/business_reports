package businessreports

import (
	"webtyp.com/crud"
	"webtyp.com/orm"
)

func (m *Module) StoreReportSetting() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}

func (m *Module) StoreReportSnapshot() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}
