package businessreports

import (
	"webtyp.com/document"
	"webtyp.com/fmt"
	"webtyp.com/json"
	"webtyp.com/lang"
	"webtyp.com/time"
)

// settlementDays es cuántos días hacia atrás se pueden elegir en el cierre diario.
const settlementDays = 60

const noAmount = "—" // la atención no tiene valor registrado: no se inventa un $0

const (
	textSettlementTitle lang.Text = "Daily settlement"
	textByService       lang.Text = "Summary by service"
	textVisitDetail     lang.Text = "Visit detail"
	textUnitValueCol    lang.Text = "Unit value"
	textSubtotalCol     lang.Text = "Subtotal"
	textHourCol         lang.Text = "Hour"
	textPatientCol      lang.Text = "Patient"
	textDayTotal        lang.Text = "Total of the day"
	textReceivedBy      lang.Text = "Received"
	textDeliveredBy     lang.Text = "Delivered by"
	signatureLine                 = "______________________________"
)

// ListSettlementDays son los días con atenciones de los últimos dos meses, el más reciente primero; hoy sale siempre.
func (m *Module) ListSettlementDays() (*SettlementDayList, error) {
	if m.dailySettlement == nil {
		return nil, ErrSourceUnavailable
	}
	today := m.todayISO()
	_, end, err := m.zone.Day(today)
	if err != nil {
		return nil, err
	}
	days, counts, err := m.dailySettlement.DailyActivityDays(m.tenantID, end-settlementDays*time.Day, end)
	if err != nil {
		return nil, err
	}
	out := SettlementDayList{}
	if len(days) == 0 || days[0] != today {
		out = append(out, &SettlementDay{IsoDate: today})
	}
	for i := range days {
		out = append(out, &SettlementDay{IsoDate: days[i], Attended: counts[i]})
	}
	return &out, nil
}

// ListSettlementStaff son los profesionales que atendieron el día isoDate (vacío = hoy) y cuántas atenciones hicieron.
func (m *Module) ListSettlementStaff(isoDate string) (*SettlementStaffList, error) {
	if m.dailySettlement == nil {
		return nil, ErrSourceUnavailable
	}
	if isoDate == "" {
		isoDate = m.todayISO()
	}
	_, _, _, ids, names, _, _, err := m.dailySettlement.DailySettlementVisits(m.tenantID, isoDate, "")
	if err != nil {
		return nil, err
	}
	out := SettlementStaffList{}
	for i, id := range ids {
		var found *SettlementStaff
		for _, s := range out {
			if s.StaffId == id {
				found = s
				break
			}
		}
		if found == nil {
			found = &SettlementStaff{IsoDate: isoDate, StaffId: id, Name: names[i]}
			out = append(out, found)
		}
		found.Attended++
	}
	return &out, nil
}

// GetDailySettlement arma la hoja del día isoDate (vacío = hoy) para un profesional, o el resumen de todos si staffID va
// vacío. Se calcula siempre: el día sigue cambiando y la hoja lleva nombres de pacientes, que no se guardan en otra tabla.
//
// Ejemplo: res, err := m.GetDailySettlement("2026-12-29", "staff-7")
func (m *Module) GetDailySettlement(isoDate, staffID string) (*ReportDocument, error) {
	if m.dailySettlement == nil {
		return nil, ErrSourceUnavailable
	}
	today := m.todayISO()
	if isoDate == "" {
		isoDate = today
	}
	hours, patients, services, _, staff, amounts, _, err := m.dailySettlement.DailySettlementVisits(m.tenantID, isoDate, staffID)
	if err != nil {
		return nil, err
	}
	title := label(textTitleDailySettlement)
	if staffID != "" && len(staff) > 0 {
		title = label(textSettlementTitle) + " · " + staff[0]
	}
	var blocks []document.Block
	switch {
	case len(hours) == 0:
		blocks = []document.Block{{Kind: document.BlockKindText, Text: label(textNoDataAvailable)}}
	case staffID == "":
		blocks = []document.Block{groupedTable(textMemberCol, staff, nil, amounts)}
	default:
		blocks = []document.Block{
			heading(textByService, 0),
			groupedTable(textServiceCol, services, unitValues(services, amounts), amounts),
			heading(textVisitDetail, len(hours)),
			visitsTable(hours, patients, services, amounts),
			{Kind: document.BlockKindSpace, SpaceMm: 16},
			signatures(staff[0]),
		}
	}
	var encoded []byte
	if err := json.Encode(baseDoc(title, dayTitle(isoDate), today, blocks), &encoded); err != nil {
		return nil, err
	}
	return &ReportDocument{
		ReportCode: ReportDailySettlement, IsoDate: isoDate, StaffId: staffID, PeriodKey: isoDate + "/" + staffID,
		IsClosed: isoDate < today, GeneratedDay: today, DocJson: string(encoded),
	}, nil
}

// dayTitle escribe el día como se lee en Chile: "29-12-2026".
func dayTitle(isoDate string) string {
	y, mo, d := parseISODate(isoDate)
	return fmt.Sprintf("%02d-%02d-%04d", d, mo, y)
}

func heading(text lang.Text, count int) document.Block {
	title := label(text)
	if count > 0 {
		title = fmt.Sprintf("%s (%d)", title, count)
	}
	return document.Block{Kind: document.BlockKindH3, Text: title}
}

func money(amount float64) string {
	if amount == 0 {
		return noAmount
	}
	return "$" + formatInt(int64(amount))
}

// unitValues es el valor de cada servicio cuando todas sus atenciones valen lo mismo; si no, queda en 0 (sin valor único).
func unitValues(services []string, amounts []float64) []float64 {
	out := make([]float64, len(services))
	for i := range services {
		out[i] = amounts[i]
		for j := range services {
			if services[j] == services[i] && amounts[j] != amounts[i] {
				out[i] = 0
				break
			}
		}
	}
	return out
}

// groupedTable suma atenciones y valor por nombre, con el total al pie. units nil = sin columna de valor unitario.
func groupedTable(nameCol lang.Text, names []string, units, amounts []float64) document.Block {
	type group struct {
		name   string
		visits int64
		unit   float64
		amount float64
	}
	var groups []group
	var total float64
	for i, name := range names {
		at := -1
		for g := range groups {
			if groups[g].name == name {
				at = g
				break
			}
		}
		if at < 0 {
			at = len(groups)
			groups = append(groups, group{name: name})
			if units != nil {
				groups[at].unit = units[i]
			}
		}
		groups[at].visits++
		groups[at].amount += amounts[i]
		total += amounts[i]
	}
	row := func(bold bool, name, visits, unit, amount string) document.TableRow {
		cells := []document.TableCell{{Text: name, Bold: bold}, {Text: visits, Bold: bold, Align: document.AlignRight}}
		if units != nil {
			cells = append(cells, document.TableCell{Text: unit, Bold: bold, Align: document.AlignRight})
		}
		return document.TableRow{Cells: append(cells, document.TableCell{Text: amount, Bold: bold, Align: document.AlignRight})}
	}
	rows := []document.TableRow{row(true, label(nameCol), label(textAttentionsDone),
		label(textUnitValueCol), label(textSubtotalCol))}
	for _, g := range groups {
		rows = append(rows, row(false, g.name, formatInt(g.visits), money(g.unit), money(g.amount)))
	}
	rows = append(rows, row(true, label(textDayTotal), formatInt(int64(len(names))), "", money(total)))
	cols := []document.TableCol{{Width: "50%"}, {Width: "25%"}, {Width: "25%"}}
	if units != nil {
		cols = []document.TableCol{{Width: "40%"}, {Width: "20%"}, {Width: "20%"}, {Width: "20%"}}
	}
	return document.Block{Kind: document.BlockKindTable, Cols: cols, Rows: rows}
}

func visitsTable(hours, patients, services []string, amounts []float64) document.Block {
	rows := []document.TableRow{{Cells: []document.TableCell{
		{Text: label(textHourCol), Bold: true},
		{Text: label(textPatientCol), Bold: true},
		{Text: label(textServiceCol), Bold: true},
		{Text: label(textAmountCol), Bold: true, Align: document.AlignRight},
	}}}
	for i := range hours {
		rows = append(rows, document.TableRow{Cells: []document.TableCell{
			{Text: hours[i]}, {Text: patients[i]}, {Text: services[i]}, {Text: money(amounts[i]), Align: document.AlignRight},
		}})
	}
	return document.Block{
		Kind: document.BlockKindTable,
		Cols: []document.TableCol{{Width: "12%"}, {Width: "38%"}, {Width: "34%"}, {Width: "16%"}},
		Rows: rows,
	}
}

func signatures(staffName string) document.Block {
	center := func(text string) document.TableCell {
		return document.TableCell{Text: text, Align: document.AlignCenter}
	}
	return document.Block{
		Kind: document.BlockKindTable,
		Cols: []document.TableCol{{Width: "50%"}, {Width: "50%"}},
		Rows: []document.TableRow{
			{Cells: []document.TableCell{center(signatureLine), center(signatureLine)}},
			{Cells: []document.TableCell{center(label(textReceivedBy) + " · " + staffName), center(label(textDeliveredBy))}},
		},
	}
}
