package businessreports

import (
	"webtyp.com/crud"
	"webtyp.com/orm"
)

func (p *ReportSetting) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if _, ok := m.findBlueprint(p.ReportCode); !ok {
		return crud.RuleAnswer{}, ErrUnknownReport
	}
	if p.TargetValue < 0 {
		return crud.RuleAnswer{}, ErrInvalidTarget
	}
	var existing ReportSetting
	err := m.db.Query(&existing).
		Where(ReportSetting_.TenantId).Eq(m.tenantID).
		Where(ReportSetting_.ReportCode).Eq(p.ReportCode).
		ReadOne()
	if err == nil {
		return crud.RuleAnswer{}, ErrDuplicateSetting
	}
	if !orm.IsNotFound(err) {
		return crud.RuleAnswer{}, err
	}
	if p.TargetValue > 0 {
		_ = m.InvalidateSnapshots(p.ReportCode)
	}
	return crud.ApplyAndPublish(), nil
}
