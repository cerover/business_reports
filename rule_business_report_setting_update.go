package businessreports

import "webtyp.com/crud"

func (p *ReportSetting) Update(a crud.CurrentUser, tx crud.Tx, old *ReportSetting, fields []string, m *Module) (crud.RuleAnswer, error) {
	for _, f := range fields {
		if f == ReportSetting_.TargetValue {
			if p.TargetValue <= 0 {
				return crud.RuleAnswer{}, ErrInvalidTarget
			}
			_ = m.InvalidateSnapshots(old.ReportCode)
		}
	}
	return crud.ApplyAndPublish(), nil
}
