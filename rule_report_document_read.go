package businessreports

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *ReportDocument) Read(a crud.CurrentUser, filter *ReportDocument, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	if filter == nil || filter.ReportCode == "" {
		return nil, ErrUnknownReport
	}
	if filter.ReportCode == ReportDailySettlement {
		doc, err := m.GetDailySettlement(filter.IsoDate, filter.StaffId)
		if err != nil {
			return nil, err
		}
		return &ReportDocumentList{doc}, nil
	}
	doc, err := m.GetReportDocument(filter.ReportCode, filter.PeriodKind, filter.ForceRefresh)
	if err != nil {
		return nil, err
	}
	return &ReportDocumentList{doc}, nil
}
