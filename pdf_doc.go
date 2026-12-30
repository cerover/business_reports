package businessreports

import (
	"webtyp.com/document"
	"webtyp.com/fmt"
	"webtyp.com/lang"
)

const (
	maxTopRows = 8

	textPeriodPrefix       lang.Text = "Period"
	textGeneratedOn        lang.Text = "Generated"
	textNoDataAvailable    lang.Text = "There are no records for this period yet."
	textDecisionHeading    lang.Text = "What decision this helps you make"
	textOthersRow          lang.Text = "Others"
	textYearCol            lang.Text = "Year"
	textAreaCol            lang.Text = "Area"
	textServiceCol         lang.Text = "Service"
	textMemberCol          lang.Text = "Team member"
	textAttendedCol        lang.Text = "Attended"
	textScheduledCol       lang.Text = "Scheduled"
	textMissedCol          lang.Text = "Missed"
	textMissedRateCol      lang.Text = "No-show %"
	textAvgMinutesCol      lang.Text = "Avg. min"
	textAttendedHoursCol   lang.Text = "Hours of care"
	textShareCol           lang.Text = "Share"
	textAmountCol          lang.Text = "Amount"
	textPeopleHelped       lang.Text = "People helped"
	textAttentionsDone     lang.Text = "Completed visits"
	textMissedSlots        lang.Text = "Missed slots"
	textNewPeople          lang.Text = "First-time visitors"
	textReturningPeople    lang.Text = "Returning visitors"
	textYearlyTrendChart   lang.Text = "Yearly evolution of completed visits"
	textMonthlyMissedChart lang.Text = "Missed slots by area"
	textTopServicesChart   lang.Text = "Most requested services"
	textTeamChart          lang.Text = "Completed visits by team member"
	textAgeGroupsChart     lang.Text = "People helped by age group"
	textFinanceChart       lang.Text = "Evolution by period"
	textAgeChildren        lang.Text = "Children (0–14)"
	textAgeYoung           lang.Text = "Young people (15–29)"
	textAgeAdults          lang.Text = "Adults (30–59)"
	textAgeOlder           lang.Text = "Older people (60+)"
)

// buildDocument arma un *document.Doc declarativo de 1 hoja Carta (D5, D10), sin importar webtyp/pdf.
func (m *Module) buildDocument(bp reportBlueprint, win periodWindow, target float64, today string) (*document.Doc, error) {
	if bp.custom && m.custom != nil {
		return m.custom.BuildCustomReport(m.tenantID, bp.code, win.kind, win.from, win.to)
	}
	switch bp.code {
	case ReportGeneralSummary:
		return m.buildGeneralSummaryDoc(win, target, today)
	case ReportMissedHours:
		return m.buildMissedHoursDoc(win, target, today)
	case ReportCommunityDemand:
		return m.buildCommunityDemandDoc(win, today)
	case ReportTeamWorkload:
		return m.buildTeamWorkloadDoc(win, today)
	case ReportCommunityReach:
		return m.buildCommunityReachDoc(win, today)
	case ReportSustainability:
		return m.buildSustainabilityDoc(win, today)
	default:
		return nil, ErrUnknownReport
	}
}

func baseDoc(title, subtitle, today string, blocks []document.Block) *document.Doc {
	head := []document.Block{
		{Kind: document.BlockKindH1, Text: title, Align: document.AlignCenter},
		{Kind: document.BlockKindText, Text: subtitle + " · " + label(textGeneratedOn) + ": " + today, Italic: true, Align: document.AlignCenter, Size: 9},
		{Kind: document.BlockKindSpace, SpaceMm: 2},
	}
	return &document.Doc{
		Keeps:                document.PrintOnly,
		Paper:                document.Letter,
		FooterPageTotalAlign: document.AlignRight,
		Blocks:               append(head, blocks...),
	}
}

func kpiRowBlock(aVal, aLbl, bVal, bLbl, cVal, cLbl string) document.Block {
	return document.Block{
		Kind: document.BlockKindTable,
		Cols: []document.TableCol{{Width: "33%"}, {Width: "34%"}, {Width: "33%"}},
		Rows: []document.TableRow{
			{Cells: []document.TableCell{
				{Text: aVal, Bold: true, Align: document.AlignCenter},
				{Text: bVal, Bold: true, Align: document.AlignCenter},
				{Text: cVal, Bold: true, Align: document.AlignCenter},
			}},
			{Cells: []document.TableCell{
				{Text: aLbl, Italic: true, Align: document.AlignCenter},
				{Text: bLbl, Italic: true, Align: document.AlignCenter},
				{Text: cLbl, Italic: true, Align: document.AlignCenter},
			}},
		},
	}
}

func decisionBlocks(advice string) []document.Block {
	return []document.Block{
		{Kind: document.BlockKindSpace, SpaceMm: 3},
		{Kind: document.BlockKindSeparator},
		{Kind: document.BlockKindH3, Text: label(textDecisionHeading)},
		{Kind: document.BlockKindText, Text: advice},
	}
}

func (m *Module) buildGeneralSummaryDoc(win periodWindow, target float64, today string) (*document.Doc, error) {
	title := label(textTitleGeneralSummary)
	sub := label(textPeriodPrefix) + ": " + win.label
	var years, sched, att, miss []int64
	if m.attendance != nil {
		var err error
		years, sched, att, miss, err = m.attendance.AttendanceByYear(m.tenantID, win.from, win.to)
		if err != nil {
			return nil, err
		}
	}
	var uniquePeople, newPeople, retPeople int64
	if m.community != nil {
		var err error
		uniquePeople, newPeople, retPeople, _, err = m.community.CommunitySummary(m.tenantID, win.from, win.to)
		if err != nil {
			return nil, err
		}
	}
	if len(years) == 0 && uniquePeople == 0 {
		return baseDoc(title, sub, today, []document.Block{{Kind: document.BlockKindText, Text: label(textNoDataAvailable)}}), nil
	}
	var totalSched, totalAtt, totalMiss int64
	for i := range years {
		totalSched += sched[i]
		totalAtt += att[i]
		totalMiss += miss[i]
	}
	missPct := pctOf(totalMiss, totalSched)
	verdict := fmt.Sprintf(
		"En %s se realizaron %s atenciones a %s personas (%s nuevas y %s que vuelven). Las horas perdidas sin aviso fueron %d %% (%s cupos) frente a una meta de %.0f %%.",
		win.label, formatInt(totalAtt), formatInt(uniquePeople), formatInt(newPeople), formatInt(retPeople), missPct, formatInt(totalMiss), target,
	)
	var chartItems []document.ChartItem
	tableRows := []document.TableRow{{Cells: []document.TableCell{
		{Text: label(textYearCol), Bold: true},
		{Text: label(textScheduledCol), Bold: true, Align: document.AlignRight},
		{Text: label(textAttendedCol), Bold: true, Align: document.AlignRight},
		{Text: label(textMissedCol), Bold: true, Align: document.AlignRight},
		{Text: label(textMissedRateCol), Bold: true, Align: document.AlignRight},
	}}}
	for i, yr := range years {
		p := pctOf(miss[i], sched[i])
		yrStr := fmt.Sprintf("%d", yr)
		chartItems = append(chartItems, document.ChartItem{
			Label:  yrStr,
			Value:  float64(att[i]),
			Detail: fmt.Sprintf("%s (%d %% faltas)", formatInt(att[i]), p),
		})
		tableRows = append(tableRows, document.TableRow{Cells: []document.TableCell{
			{Text: yrStr},
			{Text: formatInt(sched[i]), Align: document.AlignRight},
			{Text: formatInt(att[i]), Align: document.AlignRight},
			{Text: formatInt(miss[i]), Align: document.AlignRight},
			{Text: fmt.Sprintf("%d %%", p), Align: document.AlignRight},
		}})
	}
	blocks := []document.Block{
		{Kind: document.BlockKindText, Text: verdict},
		{Kind: document.BlockKindSpace, SpaceMm: 2},
		kpiRowBlock(
			formatInt(uniquePeople), label(textPeopleHelped),
			formatInt(totalAtt), label(textAttentionsDone),
			fmt.Sprintf("%d %%", missPct), label(textMissedSlots),
		),
		{Kind: document.BlockKindSpace, SpaceMm: 3},
	}
	if len(chartItems) > 0 {
		blocks = append(blocks,
			document.Block{Kind: document.BlockKindChart, ChartKind: document.ChartHorizontalBars, Text: label(textYearlyTrendChart), ChartItems: chartItems},
			document.Block{Kind: document.BlockKindTable, Cols: []document.TableCol{{Width: "16%"}, {Width: "21%"}, {Width: "21%"}, {Width: "21%"}, {Width: "21%"}}, Rows: tableRows},
		)
	}
	advice := "La asistencia está dentro de la meta definida. Mantenga el seguimiento mensual y revise el informe de demanda para abrir cupos donde más busca la comunidad."
	if float64(missPct) > target {
		recoverable := totalMiss / 3
		advice = fmt.Sprintf(
			"Las inasistencias (%d %%) superan la meta de %.0f %%. Confirmar por teléfono o mensaje el día anterior en las áreas con más faltas puede recuperar alrededor de %s cupos para otros vecinos sin sumar personal. Revise el informe 2 para ver en qué áreas concentrarse.",
			missPct, target, formatInt(recoverable),
		)
	}
	blocks = append(blocks, decisionBlocks(advice)...)
	return baseDoc(title, sub, today, blocks), nil
}

func (m *Module) buildMissedHoursDoc(win periodWindow, target float64, today string) (*document.Doc, error) {
	if m.attendance == nil {
		return nil, ErrSourceUnavailable
	}
	title := label(textTitleMissedHours)
	sub := label(textPeriodPrefix) + ": " + win.label
	groups, sched, att, miss, err := m.attendance.AttendanceByGroup(m.tenantID, win.from, win.to)
	if err != nil {
		return nil, err
	}
	if len(groups) == 0 {
		return baseDoc(title, sub, today, []document.Block{{Kind: document.BlockKindText, Text: label(textNoDataAvailable)}}), nil
	}
	// Ordenar por cupos perdidos descendente.
	type row struct {
		name             string
		sched, att, miss int64
	}
	list := make([]row, len(groups))
	var totSched, totAtt, totMiss int64
	for i := range groups {
		list[i] = row{groups[i], sched[i], att[i], miss[i]}
		totSched += sched[i]
		totAtt += att[i]
		totMiss += miss[i]
	}
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j-1].miss < list[j].miss; j-- {
			list[j-1], list[j] = list[j], list[j-1]
		}
	}
	missPct := pctOf(totMiss, totSched)
	top := list
	var restSched, restAtt, restMiss, restCount int64
	if len(list) > maxTopRows {
		top = list[:maxTopRows]
		for _, r := range list[maxTopRows:] {
			restSched += r.sched
			restAtt += r.att
			restMiss += r.miss
			restCount++
		}
	}
	var chartItems []document.ChartItem
	tableRows := []document.TableRow{{Cells: []document.TableCell{
		{Text: label(textAreaCol), Bold: true},
		{Text: label(textScheduledCol), Bold: true, Align: document.AlignRight},
		{Text: label(textAttendedCol), Bold: true, Align: document.AlignRight},
		{Text: label(textMissedCol), Bold: true, Align: document.AlignRight},
		{Text: label(textMissedRateCol), Bold: true, Align: document.AlignRight},
	}}}
	for _, r := range top {
		p := pctOf(r.miss, r.sched)
		chartItems = append(chartItems, document.ChartItem{
			Label:  r.name,
			Value:  float64(r.miss),
			Detail: fmt.Sprintf("%s (%d %%)", formatInt(r.miss), p),
			Color:  "#d9534f",
		})
		tableRows = append(tableRows, document.TableRow{Cells: []document.TableCell{
			{Text: r.name},
			{Text: formatInt(r.sched), Align: document.AlignRight},
			{Text: formatInt(r.att), Align: document.AlignRight},
			{Text: formatInt(r.miss), Align: document.AlignRight},
			{Text: fmt.Sprintf("%d %%", p), Align: document.AlignRight},
		}})
	}
	if restCount > 0 {
		p := pctOf(restMiss, restSched)
		tableRows = append(tableRows, document.TableRow{Cells: []document.TableCell{
			{Text: fmt.Sprintf("%s (%d)", label(textOthersRow), restCount), Italic: true},
			{Text: formatInt(restSched), Align: document.AlignRight},
			{Text: formatInt(restAtt), Align: document.AlignRight},
			{Text: formatInt(restMiss), Align: document.AlignRight},
			{Text: fmt.Sprintf("%d %%", p), Align: document.AlignRight},
		}})
	}
	verdict := fmt.Sprintf(
		"De %s horas agendadas en %s, %s no se utilizaron sin aviso (%d %%). El área con más cupos perdidos fue %s (%s citas).",
		formatInt(totSched), win.label, formatInt(totMiss), missPct, list[0].name, formatInt(list[0].miss),
	)
	advice := fmt.Sprintf(
		"Priorice la confirmación el día anterior en %s: bajar sus faltas a la meta de %.0f %% libera cupos de forma inmediata para vecinos en espera.",
		list[0].name, target,
	)
	blocks := []document.Block{
		{Kind: document.BlockKindText, Text: verdict},
		{Kind: document.BlockKindSpace, SpaceMm: 2},
		kpiRowBlock(
			formatInt(totSched), label(textScheduledCol),
			formatInt(totAtt), label(textAttendedCol),
			fmt.Sprintf("%d %%", missPct), label(textMissedRateCol),
		),
		{Kind: document.BlockKindSpace, SpaceMm: 3},
		{Kind: document.BlockKindChart, ChartKind: document.ChartHorizontalBars, Text: label(textMonthlyMissedChart), ChartItems: chartItems},
		{Kind: document.BlockKindTable, Cols: []document.TableCol{{Width: "36%"}, {Width: "16%"}, {Width: "16%"}, {Width: "16%"}, {Width: "16%"}}, Rows: tableRows},
	}
	blocks = append(blocks, decisionBlocks(advice)...)
	return baseDoc(title, sub, today, blocks), nil
}

func (m *Module) buildCommunityDemandDoc(win periodWindow, today string) (*document.Doc, error) {
	if m.services == nil {
		return nil, ErrSourceUnavailable
	}
	title := label(textTitleCommunityDemand)
	sub := label(textPeriodPrefix) + ": " + win.label
	names, counts, avgMin, err := m.services.DemandByService(m.tenantID, win.from, win.to)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return baseDoc(title, sub, today, []document.Block{{Kind: document.BlockKindText, Text: label(textNoDataAvailable)}}), nil
	}
	type row struct {
		name   string
		count  int64
		avgMin int64
	}
	list := make([]row, len(names))
	var total int64
	for i := range names {
		am := int64(0)
		if i < len(avgMin) {
			am = avgMin[i]
		}
		list[i] = row{names[i], counts[i], am}
		total += counts[i]
	}
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j-1].count < list[j].count; j-- {
			list[j-1], list[j] = list[j], list[j-1]
		}
	}
	top := list
	var restTotal, restCount int64
	if len(list) > maxTopRows {
		top = list[:maxTopRows]
		for _, r := range list[maxTopRows:] {
			restTotal += r.count
			restCount++
		}
	}
	var chartItems []document.ChartItem
	tableRows := []document.TableRow{{Cells: []document.TableCell{
		{Text: label(textServiceCol), Bold: true},
		{Text: label(textAttentionsDone), Bold: true, Align: document.AlignRight},
		{Text: label(textShareCol), Bold: true, Align: document.AlignRight},
		{Text: label(textAvgMinutesCol), Bold: true, Align: document.AlignRight},
	}}}
	for _, r := range top {
		p := pctOf(r.count, total)
		chartItems = append(chartItems, document.ChartItem{
			Label:  r.name,
			Value:  float64(r.count),
			Detail: fmt.Sprintf("%s (%d %%)", formatInt(r.count), p),
		})
		tableRows = append(tableRows, document.TableRow{Cells: []document.TableCell{
			{Text: r.name},
			{Text: formatInt(r.count), Align: document.AlignRight},
			{Text: fmt.Sprintf("%d %%", p), Align: document.AlignRight},
			{Text: fmt.Sprintf("%d min", r.avgMin), Align: document.AlignRight},
		}})
	}
	if restCount > 0 {
		p := pctOf(restTotal, total)
		tableRows = append(tableRows, document.TableRow{Cells: []document.TableCell{
			{Text: fmt.Sprintf("%s (%d)", label(textOthersRow), restCount), Italic: true},
			{Text: formatInt(restTotal), Align: document.AlignRight},
			{Text: fmt.Sprintf("%d %%", p), Align: document.AlignRight},
			{Text: "—", Align: document.AlignRight},
		}})
	}
	verdict := fmt.Sprintf(
		"En %s se registraron %s prestaciones en %d servicios distintos. «%s» concentra el %d %% de la demanda.",
		win.label, formatInt(total), len(list), list[0].name, pctOf(list[0].count, total),
	)
	advice := fmt.Sprintf(
		"Asegure suficiente disponibilidad de box y profesionales en «%s» y los 3 servicios principales, y revise si los servicios con muy baja demanda necesitan mayor difusión en la comunidad.",
		list[0].name,
	)
	blocks := []document.Block{
		{Kind: document.BlockKindText, Text: verdict},
		{Kind: document.BlockKindSpace, SpaceMm: 2},
		{Kind: document.BlockKindChart, ChartKind: document.ChartHorizontalBars, Text: label(textTopServicesChart), ChartItems: chartItems},
		{Kind: document.BlockKindTable, Cols: []document.TableCol{{Width: "46%"}, {Width: "18%"}, {Width: "18%"}, {Width: "18%"}}, Rows: tableRows},
	}
	blocks = append(blocks, decisionBlocks(advice)...)
	return baseDoc(title, sub, today, blocks), nil
}

func (m *Module) buildTeamWorkloadDoc(win periodWindow, today string) (*document.Doc, error) {
	if m.team == nil {
		return nil, ErrSourceUnavailable
	}
	title := label(textTitleTeamWorkload)
	sub := label(textPeriodPrefix) + ": " + win.label
	names, areas, sched, att, careHrs, err := m.team.WorkloadByMember(m.tenantID, win.from, win.to)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return baseDoc(title, sub, today, []document.Block{{Kind: document.BlockKindText, Text: label(textNoDataAvailable)}}), nil
	}
	type row struct {
		name, area string
		sched, att int64
		careHours  float64
	}
	list := make([]row, len(names))
	for i := range names {
		ar := ""
		if i < len(areas) {
			ar = areas[i]
		}
		ah := 0.0
		if i < len(careHrs) {
			ah = careHrs[i]
		}
		list[i] = row{names[i], ar, sched[i], att[i], ah}
	}
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j-1].att < list[j].att; j-- {
			list[j-1], list[j] = list[j], list[j-1]
		}
	}
	top := list
	var restSched, restAtt, restCount int64
	if len(list) > maxTopRows {
		top = list[:maxTopRows]
		for _, r := range list[maxTopRows:] {
			restSched += r.sched
			restAtt += r.att
			restCount++
		}
	}
	var chartItems []document.ChartItem
	tableRows := []document.TableRow{{Cells: []document.TableCell{
		{Text: label(textMemberCol), Bold: true},
		{Text: label(textAreaCol), Bold: true},
		{Text: label(textAttendedCol), Bold: true, Align: document.AlignRight},
		{Text: label(textScheduledCol), Bold: true, Align: document.AlignRight},
		{Text: label(textAttendedHoursCol), Bold: true, Align: document.AlignRight},
	}}}
	for _, r := range top {
		p := pctOf(r.att, r.sched)
		chartItems = append(chartItems, document.ChartItem{
			Label:  r.name,
			Value:  float64(r.att),
			Detail: fmt.Sprintf("%s (%d %% efect.)", formatInt(r.att), p),
		})
		tableRows = append(tableRows, document.TableRow{Cells: []document.TableCell{
			{Text: r.name},
			{Text: r.area},
			{Text: formatInt(r.att), Align: document.AlignRight},
			{Text: formatInt(r.sched), Align: document.AlignRight},
			{Text: fmt.Sprintf("%.0f h", r.careHours), Align: document.AlignRight},
		}})
	}
	if restCount > 0 {
		tableRows = append(tableRows, document.TableRow{Cells: []document.TableCell{
			{Text: fmt.Sprintf("%s (%d)", label(textOthersRow), restCount), Italic: true},
			{Text: "—"},
			{Text: formatInt(restAtt), Align: document.AlignRight},
			{Text: formatInt(restSched), Align: document.AlignRight},
			{Text: "—", Align: document.AlignRight},
		}})
	}
	verdict := fmt.Sprintf(
		"Participaron %d integrantes del equipo en %s. Quien más atenciones realizó fue %s (%s citas atendidas).",
		len(list), win.label, list[0].name, formatInt(list[0].att),
	)
	advice := "Revise si los profesionales con mayor carga necesitan apoyo de turno en los días de mayor demanda y derive nuevas horas a quienes tienen menos citas."
	blocks := []document.Block{
		{Kind: document.BlockKindText, Text: verdict},
		{Kind: document.BlockKindSpace, SpaceMm: 2},
		{Kind: document.BlockKindChart, ChartKind: document.ChartHorizontalBars, Text: label(textTeamChart), ChartItems: chartItems},
		{Kind: document.BlockKindTable, Cols: []document.TableCol{{Width: "30%"}, {Width: "24%"}, {Width: "15%"}, {Width: "15%"}, {Width: "16%"}}, Rows: tableRows},
	}
	blocks = append(blocks, decisionBlocks(advice)...)
	return baseDoc(title, sub, today, blocks), nil
}

// ageBands son los 4 tramos de edad del informe de comunidad.
var ageBands = []struct {
	label    lang.Text
	from, to int64
}{
	{textAgeChildren, 0, 14},
	{textAgeYoung, 15, 29},
	{textAgeAdults, 30, 59},
	{textAgeOlder, 60, 200},
}

func (m *Module) buildCommunityReachDoc(win periodWindow, today string) (*document.Doc, error) {
	if m.community == nil {
		return nil, ErrSourceUnavailable
	}
	title := label(textTitleCommunityReach)
	sub := label(textPeriodPrefix) + ": " + win.label
	unique, newP, retP, ages, err := m.community.CommunitySummary(m.tenantID, win.from, win.to)
	if err != nil {
		return nil, err
	}
	if unique == 0 {
		return baseDoc(title, sub, today, []document.Block{{Kind: document.BlockKindText, Text: label(textNoDataAvailable)}}), nil
	}
	var chartItems []document.ChartItem
	if len(ages) > 0 {
		for _, band := range ageBands {
			var count int64
			for _, age := range ages {
				if age >= band.from && age <= band.to {
					count++
				}
			}
			chartItems = append(chartItems, document.ChartItem{
				Label:  label(band.label),
				Value:  float64(count),
				Detail: fmt.Sprintf("%s (%d %%)", formatInt(count), pctOf(count, int64(len(ages)))),
			})
		}
	}
	verdict := fmt.Sprintf(
		"En %s ayudamos a %s personas distintas: %s vinieron por primera vez (%d %%) y %s continuaron atendiéndose con nosotros (%d %%).",
		win.label, formatInt(unique), formatInt(newP), pctOf(newP, unique), formatInt(retP), pctOf(retP, unique),
	)
	advice := "Conocer los tramos de edad que más se atienden ayuda a planificar campañas de prevención y horarios accesibles para quienes más lo necesitan."
	blocks := []document.Block{
		{Kind: document.BlockKindText, Text: verdict},
		{Kind: document.BlockKindSpace, SpaceMm: 2},
		kpiRowBlock(
			formatInt(unique), label(textPeopleHelped),
			formatInt(newP), label(textNewPeople),
			formatInt(retP), label(textReturningPeople),
		),
		{Kind: document.BlockKindSpace, SpaceMm: 3},
	}
	if len(chartItems) > 0 {
		blocks = append(blocks, document.Block{Kind: document.BlockKindChart, ChartKind: document.ChartHorizontalBars, Text: label(textAgeGroupsChart), ChartItems: chartItems})
	}
	blocks = append(blocks, decisionBlocks(advice)...)
	return baseDoc(title, sub, today, blocks), nil
}

func (m *Module) buildSustainabilityDoc(win periodWindow, today string) (*document.Doc, error) {
	if m.finance == nil {
		return nil, ErrSourceUnavailable
	}
	title := label(textTitleSustainability)
	sub := label(textPeriodPrefix) + ": " + win.label
	labels, totals, currency, err := m.finance.RevenueByPeriod(m.tenantID, win.from, win.to)
	if err != nil {
		return nil, err
	}
	if len(labels) == 0 {
		return baseDoc(title, sub, today, []document.Block{{Kind: document.BlockKindText, Text: label(textNoDataAvailable)}}), nil
	}
	var sum float64
	var chartItems []document.ChartItem
	tableRows := []document.TableRow{{Cells: []document.TableCell{
		{Text: label(textPeriodPrefix), Bold: true},
		{Text: label(textAmountCol) + " (" + currency + ")", Bold: true, Align: document.AlignRight},
	}}}
	for i := range labels {
		sum += totals[i]
		valStr := formatInt(int64(totals[i])) + " " + currency
		chartItems = append(chartItems, document.ChartItem{Label: labels[i], Value: totals[i], Detail: valStr})
		tableRows = append(tableRows, document.TableRow{Cells: []document.TableCell{
			{Text: labels[i]},
			{Text: valStr, Align: document.AlignRight},
		}})
	}
	verdict := fmt.Sprintf("Total registrado en %s: %s %s.", win.label, formatInt(int64(sum)), currency)
	advice := "Compare la evolución de aportes frente a los gastos fijos mensuales para anticipar necesidades de presupuesto."
	blocks := []document.Block{
		{Kind: document.BlockKindText, Text: verdict},
		{Kind: document.BlockKindSpace, SpaceMm: 2},
		{Kind: document.BlockKindChart, ChartKind: document.ChartHorizontalBars, Text: label(textFinanceChart), ChartItems: chartItems},
		{Kind: document.BlockKindTable, Cols: []document.TableCol{{Width: "60%"}, {Width: "40%"}}, Rows: tableRows},
	}
	blocks = append(blocks, decisionBlocks(advice)...)
	return baseDoc(title, sub, today, blocks), nil
}

func pctOf(part, whole int64) int64 {
	if whole <= 0 || part <= 0 {
		return 0
	}
	return (part*100 + whole/2) / whole
}

// formatInt formatea enteros con separador de miles (ej. 11340 → "11.340").
func formatInt(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var out []byte
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
		if len(s) > rem {
			out = append(out, '.')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out = append(out, '.')
		}
		out = append(out, s[i:i+3]...)
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}
