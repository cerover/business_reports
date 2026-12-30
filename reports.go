package businessreports

import (
	"webtyp.com/fmt"
	"webtyp.com/json"
	"webtyp.com/lang"
	"webtyp.com/orm"
	"webtyp.com/storage"
	"webtyp.com/time"
)

// Claves de idioma en inglés para el catálogo de informes (traducidas en lang.json).
const (
	textTitleDailySettlement lang.Text = "Daily settlement by professional"
	textSubDailySettlement   lang.Text = "Visits, services and value per professional on the chosen day"
	textBadgeDaily           lang.Text = "Daily"
	textTitleGeneralSummary  lang.Text = "General summary: how are we doing?"
	textSubGeneralSummary    lang.Text = "People helped, yearly progress and main improvement"
	textBadgeSummary         lang.Text = "Summary"
	textTitleMissedHours     lang.Text = "Missed hours and no-shows"
	textSubMissedHours       lang.Text = "Unannounced missed slots by month and area to recover capacity"
	textBadgeSchedule        lang.Text = "Schedule"
	textTitleCommunityDemand lang.Text = "Most requested services"
	textSubCommunityDemand   lang.Text = "Services with highest demand and where to open more hours"
	textBadgeServices        lang.Text = "Services"
	textTitleTeamWorkload    lang.Text = "Team workload and hours"
	textSubTeamWorkload      lang.Text = "Who has a full schedule and where hours are available"
	textBadgeTeam            lang.Text = "Team"
	textTitleCommunityReach  lang.Text = "Who we are helping"
	textSubCommunityReach    lang.Text = "Age groups, returning people and neighborhoods"
	textBadgeCommunity       lang.Text = "Community"
	textTitleSustainability  lang.Text = "Sustainability and contributions"
	textSubSustainability    lang.Text = "Contributions and income evolution by period"
	textBadgeFinance         lang.Text = "Finance"
	textTargetUnitPercent    lang.Text = "%"
)

type reportBlueprint struct {
	code        string
	title       lang.Text
	subtitle    lang.Text
	badge       lang.Text
	priority    int64
	hasTarget   bool
	targetValue float64
	targetUnit  lang.Text
	custom      bool
	customTitle string
	customSub   string
	customBadge string
}

// availableBlueprints devuelve los informes que tienen fuente conectada en Deps (D2, D4).
func (m *Module) availableBlueprints() []reportBlueprint {
	var out []reportBlueprint
	if m.dailySettlement != nil {
		out = append(out, reportBlueprint{
			code: ReportDailySettlement, title: textTitleDailySettlement, subtitle: textSubDailySettlement,
			badge: textBadgeDaily, priority: 1,
		})
	}
	if m.attendance != nil || m.community != nil {
		out = append(out, reportBlueprint{
			code: ReportGeneralSummary, title: textTitleGeneralSummary, subtitle: textSubGeneralSummary,
			badge: textBadgeSummary, priority: 2, hasTarget: true, targetValue: defaultNoShowTarget(m.profile), targetUnit: textTargetUnitPercent,
		})
	}
	if m.attendance != nil {
		out = append(out, reportBlueprint{
			code: ReportMissedHours, title: textTitleMissedHours, subtitle: textSubMissedHours,
			badge: textBadgeSchedule, priority: 3, hasTarget: true, targetValue: defaultNoShowTarget(m.profile), targetUnit: textTargetUnitPercent,
		})
	}
	if m.services != nil {
		out = append(out, reportBlueprint{
			code: ReportCommunityDemand, title: textTitleCommunityDemand, subtitle: textSubCommunityDemand,
			badge: textBadgeServices, priority: 4,
		})
	}
	if m.team != nil {
		out = append(out, reportBlueprint{
			code: ReportTeamWorkload, title: textTitleTeamWorkload, subtitle: textSubTeamWorkload,
			badge: textBadgeTeam, priority: 5,
		})
	}
	if m.community != nil {
		out = append(out, reportBlueprint{
			code: ReportCommunityReach, title: textTitleCommunityReach, subtitle: textSubCommunityReach,
			badge: textBadgeCommunity, priority: 6,
		})
	}
	if m.finance != nil {
		out = append(out, reportBlueprint{
			code: ReportSustainability, title: textTitleSustainability, subtitle: textSubSustainability,
			badge: textBadgeFinance, priority: 7,
		})
	}
	if m.custom != nil {
		codes, titles, subs, badges := m.custom.CustomReportMeta()
		for i, code := range codes {
			title, sub, badge := code, "", ""
			if i < len(titles) {
				title = titles[i]
			}
			if i < len(subs) {
				sub = subs[i]
			}
			if i < len(badges) {
				badge = badges[i]
			}
			out = append(out, reportBlueprint{
				code: code, priority: int64(len(out) + 1), custom: true,
				customTitle: title, customSub: sub, customBadge: badge,
			})
		}
	}
	return out
}

func defaultNoShowTarget(profile string) float64 {
	if profile == ProfilePrivateClinic {
		return 10
	}
	return 15
}

func (m *Module) findBlueprint(code string) (reportBlueprint, bool) {
	for _, bp := range m.availableBlueprints() {
		if bp.code == code {
			return bp, true
		}
	}
	return reportBlueprint{}, false
}

func (m *Module) loadSettings() ([]*ReportSetting, error) {
	var rows ReportSettingList
	err := m.db.Query(&ReportSetting{}).
		Where(ReportSetting_.TenantId).Eq(m.tenantID).
		ReadList(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func findSetting(rows []*ReportSetting, code string) *ReportSetting {
	for _, r := range rows {
		if r.ReportCode == code {
			return r
		}
	}
	return nil
}

// ListCatalog devuelve la lista ordenada de informes disponibles aplicando las preferencias guardadas (D2, D11).
func (m *Module) ListCatalog(includeHidden bool) (*ReportCatalogList, error) {
	bps := m.availableBlueprints()
	settings, err := m.loadSettings()
	if err != nil {
		return nil, err
	}
	var items ReportCatalogList
	for _, bp := range bps {
		priority := bp.priority
		hidden := false
		target := bp.targetValue
		settingID := ""
		if st := findSetting(settings, bp.code); st != nil {
			settingID = st.Id
			if st.Priority > 0 {
				priority = st.Priority
			}
			hidden = st.Hidden
			if st.TargetValue > 0 {
				target = st.TargetValue
			}
		}
		if hidden && !includeHidden {
			continue
		}
		title := label(bp.title)
		sub := label(bp.subtitle)
		badge := label(bp.badge)
		if bp.custom {
			title, sub, badge = bp.customTitle, bp.customSub, bp.customBadge
		}
		items = append(items, &ReportCatalog{
			SettingId:   settingID,
			ReportCode:  bp.code,
			Title:       title,
			Subtitle:    sub,
			Badge:       fmt.Sprintf("%d · %s", priority, badge),
			Priority:    priority,
			Hidden:      hidden,
			HasTarget:   bp.hasTarget,
			TargetValue: target,
			TargetUnit:  string(bp.targetUnit),
		})
	}
	// Orden estable por prioridad ascendente, luego código (sin map ni sort genérico innecesario).
	for i := 1; i < len(items); i++ {
		for j := i; j > 0; j-- {
			a, b := items[j-1], items[j]
			if a.Priority > b.Priority || (a.Priority == b.Priority && a.ReportCode > b.ReportCode) {
				items[j-1], items[j] = b, a
			} else {
				break
			}
		}
	}
	// Renumerar prefijo visible 1..N según el orden real.
	for i, it := range items {
		badgeBase := badgeLabelFor(bps, it.ReportCode)
		it.Badge = fmt.Sprintf("%d · %s", i+1, badgeBase)
	}
	return &items, nil
}

func badgeLabelFor(bps []reportBlueprint, code string) string {
	for _, bp := range bps {
		if bp.code == code {
			if bp.custom {
				return bp.customBadge
			}
			return label(bp.badge)
		}
	}
	return ""
}

type periodWindow struct {
	kind     string
	key      string
	label    string
	isClosed bool
	from     time.Unix
	to       time.Unix
}

// resolvePeriod traduce el período elegido (D8) a rangos exactos en la hora local y marca si está cerrado (D7).
func (m *Module) resolvePeriod(kind string) (periodWindow, error) {
	if kind == "" {
		kind = PeriodRecentYears
	}
	now := m.nowUnix()
	y, _, _ := parseISODate(m.zone.Date(now))
	win := periodWindow{kind: kind, to: now}
	first := y
	switch kind {
	case PeriodRecentYears:
		first = y - 2
		win.key, win.label = fmt.Sprintf("recent_years:%d", y), fmt.Sprintf("%d – %d", first, y)
	case PeriodLastYear:
		first = y - 1
		win.key, win.label, win.isClosed = fmt.Sprintf("last_year:%d", first), fmt.Sprintf("%d", first), true
	case PeriodCurrentYear:
		win.key, win.label = fmt.Sprintf("current_year:%d", y), fmt.Sprintf("%d", y)
	default:
		return periodWindow{}, ErrInvalidPeriod
	}
	var err error
	if win.from, err = m.zone.At(fmt.Sprintf("%04d-01-01", first), 0); err != nil {
		return periodWindow{}, err
	}
	if win.isClosed {
		win.to, err = m.zone.At(fmt.Sprintf("%04d-01-01", y), 0)
	}
	return win, err
}

func parseISODate(iso string) (year, month, day int) {
	if len(iso) < 10 {
		return 2026, 1, 1
	}
	year = atoiSmall(iso[0:4])
	month = atoiSmall(iso[5:7])
	day = atoiSmall(iso[8:10])
	if year == 0 {
		year = 2026
	}
	if month < 1 || month > 12 {
		month = 1
	}
	if day < 1 || day > 31 {
		day = 1
	}
	return year, month, day
}

func atoiSmall(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			n = n*10 + int(s[i]-'0')
		}
	}
	return n
}

// GetReportDocument devuelve el documento declarativo en JSON, usando caché cuando está vigente (D7).
func (m *Module) GetReportDocument(reportCode, periodKind string, forceRefresh bool) (*ReportDocument, error) {
	bp, ok := m.findBlueprint(reportCode)
	if !ok || reportCode == ReportDailySettlement { // el cierre diario se pide por día: GetDailySettlement
		return nil, ErrUnknownReport
	}
	win, err := m.resolvePeriod(periodKind)
	if err != nil {
		return nil, err
	}
	settings, err := m.loadSettings()
	if err != nil {
		return nil, err
	}
	target := bp.targetValue
	if st := findSetting(settings, reportCode); st != nil && st.TargetValue > 0 {
		target = st.TargetValue
	}
	today := m.todayISO()

	// Buscar en caché si no se pidió recálculo manual.
	var cached ReportSnapshot
	cacheFound := false
	err = m.db.Query(&cached).
		Where(ReportSnapshot_.TenantId).Eq(m.tenantID).
		Where(ReportSnapshot_.ReportCode).Eq(reportCode).
		Where(ReportSnapshot_.PeriodKey).Eq(win.key).
		ReadOne()
	if err == nil {
		cacheFound = true
		if !forceRefresh && (cached.IsClosed || cached.GeneratedDay == today) {
			return &ReportDocument{
				ReportCode:   reportCode,
				PeriodKey:    win.key,
				IsClosed:     cached.IsClosed,
				FromCache:    true,
				GeneratedDay: cached.GeneratedDay,
				DocJson:      cached.DocJson,
			}, nil
		}
	} else if !orm.IsNotFound(err) {
		return nil, err
	}

	doc, err := m.buildDocument(bp, win, target, today)
	if err != nil {
		return nil, err
	}
	var encoded []byte
	if err := json.Encode(doc, &encoded); err != nil {
		return nil, err
	}
	docJSON := string(encoded)

	if cacheFound {
		cached.IsClosed = win.isClosed
		cached.GeneratedDay = today
		cached.DocJson = docJSON
		cached.UpdatedAt = time.NowNano()
		if err := m.db.Update(&cached, storage.Eq(ReportSnapshot_.Id, cached.Id)); err != nil {
			return nil, err
		}
	} else {
		row := &ReportSnapshot{
			Id:           m.ids.NewID(),
			TenantId:     m.tenantID,
			ReportCode:   reportCode,
			PeriodKey:    win.key,
			IsClosed:     win.isClosed,
			GeneratedDay: today,
			DocJson:      docJSON,
			UpdatedAt:    time.NowNano(),
		}
		if err := m.db.Create(row); err != nil {
			return nil, err
		}
	}

	return &ReportDocument{
		ReportCode:   reportCode,
		PeriodKey:    win.key,
		IsClosed:     win.isClosed,
		FromCache:    false,
		GeneratedDay: today,
		DocJson:      docJSON,
	}, nil
}

// InvalidateSnapshots borra los snapshots cacheados de un informe cuando cambia su meta (D7, D11).
func (m *Module) InvalidateSnapshots(reportCode string) error {
	return m.db.Delete(
		&ReportSnapshot{},
		storage.Eq(ReportSnapshot_.TenantId, m.tenantID),
		storage.Eq(ReportSnapshot_.ReportCode, reportCode),
	)
}
