package ui

import (
	businessreports "github.com/cerover/business_reports"
	"webtyp.com/components/actionbutton"
	"webtyp.com/components/mediaviewer"
	"webtyp.com/components/modaldialog"
	"webtyp.com/components/rowmenu"
	"webtyp.com/components/searchbar"
	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/targetlist"
	"webtyp.com/components/undobar"
	"webtyp.com/crud"
	"webtyp.com/document"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/json"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NameReportStage identifica el widget de la pantalla de informes.
const NameReportStage = widget.Name("reportstage")

const (
	PartControls     = widget.Part("controls")
	PartDaily        = widget.Part("daily") // día y profesional del cierre diario, en una sola fila
	PartDailyField   = widget.Part("daily-field")
	PartModalBody    = widget.Part("modal-body")
	PartModalInput   = widget.Part("modal-input")
	PartModalActions = widget.Part("modal-actions")
)

var (
	clsRoot         = NameReportStage.Root()
	clsControls     = NameReportStage.Class(PartControls)
	clsDaily        = NameReportStage.Class(PartDaily)
	clsDailyField   = NameReportStage.Class(PartDailyField)
	clsModalBody    = NameReportStage.Class(PartModalBody)
	clsModalInput   = NameReportStage.Class(PartModalInput)
	clsModalActions = NameReportStage.Class(PartModalActions)
)

// searchThreshold es desde cuántos informes conviene buscar en vez de leer la lista.
const searchThreshold = 9

const (
	descReports       lang.Text = "Management reports in order of priority. Pick one on the right to read it or print it."
	textAllStaff      lang.Text = "All professionals"
	textDay           lang.Text = "Day"
	textRecentYears   lang.Text = "Recent years"
	textLastYear      lang.Text = "Last year"
	textCurrentYear   lang.Text = "This year"
	textSearchReports lang.Text = "Search report..."
	textRefreshNow    lang.Text = "Refresh data now"
	textChangeTarget  lang.Text = "Change target..."
	textMoveUp        lang.Text = "Move up"
	textMoveDown      lang.Text = "Move down"
	textHideReport    lang.Text = "Hide report"
	textReportHidden  lang.Text = "Report hidden"
	textSave          lang.Text = "Save"
	textCancel        lang.Text = "Cancel"
	textTargetPrompt  lang.Text = "Target value"
)

type docCacheEntry struct {
	key      string
	rendered document.Rendered
}

// ReportStage sostiene la tarjeta izquierda (mediaviewer con PDF directo) y el estado de la pantalla de informes (D5, D12).
type ReportStage struct {
	Element
	viewer      *mediaviewer.MediaViewer
	targetModal *modaldialog.ModalDialog
	onActivate  func()
	useNotifier func(view.Notifier)
	activated   bool
}

func (r *ReportStage) WidgetName() widget.Name { return NameReportStage }
func (r *ReportStage) WidgetKind() widget.Kind { return widget.Region }

// Activate carga el catálogo y abre el primer informe la primera vez que la pantalla se vuelve visible (regla lazy).
func (r *ReportStage) Activate() {
	if r.activated {
		return
	}
	r.activated = true
	if r.onActivate != nil {
		r.onActivate()
	}
}

// UseNotifier recibe el aviso de la app: una lectura que falla se dice, nunca deja la pantalla vacía en silencio.
func (r *ReportStage) UseNotifier(n view.Notifier) {
	if r.useNotifier != nil {
		r.useNotifier(n)
	}
}

func (r *ReportStage) Render() *Element {
	return html.Div().Set(clsRoot.AsAttr()).Child(r.viewer.Render(), r.targetModal.Render())
}

type screenState struct {
	caller   router.Caller
	renderer document.Renderer
	viewer   *mediaviewer.MediaViewer
	list     *targetlist.TargetList
	undo     *undobar.UndoBar
	focus    *view.CardFocus
	notifier view.Notifier

	selected   *SignalString
	countText  *SignalString
	period     string
	searchTerm string

	// Cierre diario (P13): qué día y de quién.
	zone        time.Zone
	isDaily     *SignalBool
	longList    *SignalBool // la lista es larga: se muestra el buscador
	dayPicker   *selectsearch.SelectSearch
	staffPicker *selectsearch.SelectSearch
	day         string
	staffID     string

	allItems      []*businessreports.ReportCatalog
	filteredItems []*businessreports.ReportCatalog
	docCache      []docCacheEntry
	currentDoc    *document.Doc
	currentKey    string
	drawSeq       int
	openSeq       int

	// Modal para cambiar meta (D11).
	modal      *modaldialog.ModalDialog
	modalCode  string
	modalValue *SignalString
}

// Screens declara la pantalla «Informes» del módulo business_reports:
// tarjeta izquierda = PDF directo en mediaviewer (sin título extra, D12);
// tarjeta derecha = selector de período, buscador y lista priorizada estilo «Servicios» (D5, D8, D11).
//
// Ejemplo: screens := ui.Screens(d)
func Screens(d view.BrowserDeps) []view.Screen {
	var renderer document.Renderer
	if d.Documents != nil {
		renderer = d.Documents.Require(document.PrintOnly, document.Letter)
	}
	st := &screenState{
		caller:     d.Caller,
		renderer:   renderer,
		viewer:     mediaviewer.New(),
		undo:       &undobar.UndoBar{},
		focus:      view.NewCardFocus(),
		selected:   NewString(""),
		countText:  NewString("0 / 0"),
		period:     businessreports.PeriodRecentYears,
		zone:       d.Zone,
		isDaily:    NewBool(false),
		longList:   NewBool(false),
		modalValue: NewString("15"),
	}
	st.initModal()

	if d.Documents != nil {
		d.Documents.OnLetterheadChange(func() {
			// Al llegar o cambiar el membrete de la institución, redibuja el PDF actual sin recalcular la BD.
			st.docCache = nil
			if st.currentDoc != nil {
				st.renderDocToViewer(st.currentDoc, st.currentKey)
			}
		})
	}

	periodControl := &segmentedcontrol.SegmentedControl{
		Selected: businessreports.PeriodRecentYears,
		Options: []segmentedcontrol.Option{
			{Value: businessreports.PeriodRecentYears, Label: textRecentYears},
			{Value: businessreports.PeriodLastYear, Label: textLastYear},
			{Value: businessreports.PeriodCurrentYear, Label: textCurrentYear},
		},
		OnChange: func(val string) {
			st.period = val
			if code := st.selected.Get(); code != "" {
				st.openReport(code, false)
			}
		},
	}

	search := &searchbar.SearchBar{
		Placeholder: textSearchReports,
		Live:        true,
	}
	search.OnFilterChange(func(term string) {
		st.searchTerm = fmt.Convert(term).ToLower().TrimSpace().String()
		st.applyFilter()
	})

	st.list = &targetlist.TargetList{
		Selected: st.selected,
		OnSelect: func(it model.Item) {
			st.openReport(it.ID, false)
			st.focus.ShowPrimary()
		},
		Menu: st.menuForRow,
	}

	st.dayPicker = &selectsearch.SelectSearch{
		Placeholder: textDay,
		OnSelect: func(id, _ string) {
			st.day, st.staffID = id, ""
			st.staffPicker.Select("")
			st.loadSettlementStaff()
			st.openReport(businessreports.ReportDailySettlement, false)
		},
	}
	st.staffPicker = &selectsearch.SelectSearch{
		Placeholder: textAllStaff,
		Clearable:   true,
		OnSelect: func(id, _ string) {
			st.staffID = id
			st.openReport(businessreports.ReportDailySettlement, false)
		},
	}

	controls := html.Div().Set(clsControls.AsAttr()).Child(
		html.Div().BindAttrBoolFunc("hidden", st.isDaily.Get).Child(periodControl),
		html.Div().BindAttrBoolFunc("hidden", func() bool { return !st.isDaily.Get() }).Child(
			html.Div().Set(clsDaily.AsAttr()).Child(
				html.Div().Set(clsDailyField.AsAttr()).Child(st.dayPicker),
				html.Div().Set(clsDailyField.AsAttr()).Child(st.staffPicker),
			),
		),
		html.Div().BindAttrBoolFunc("hidden", func() bool { return !st.longList.Get() }).Child(search),
	)

	stage := &ReportStage{
		viewer:      st.viewer,
		targetModal: st.modal,
		onActivate:  st.loadCatalog,
		useNotifier: func(n view.Notifier) { st.notifier = n },
	}

	return []view.Screen{{
		ID:          ID,
		Label:       Label,
		Icon:        string(IconReports),
		Permission:  model.ResourceOf(&businessreports.ReportCatalogModel),
		Help:        descReports,
		PrimaryCard: stage,
		SecondaryCard: view.SecondaryCard{
			Controls: controls,
			List:     st.list,
			Footer:   st.undo,
		},
		Focus: st.focus,
	}}
}

func (st *screenState) initModal() {
	inp := html.Input("number").
		Set(clsModalInput.AsAttr()).
		BindAttr("value", st.modalValue).
		OnInput(func(e Event) { st.modalValue.Set(e.TargetValue()) })
	saveBtn := &actionbutton.ActionButton{
		Text:    textSave,
		Variant: actionbutton.Primary,
		OnClick: func(Event) {
			st.saveTargetValue(st.modalCode, st.modalValue.Get())
			st.modal.Close()
		},
	}
	cancelBtn := &actionbutton.ActionButton{
		Text:    textCancel,
		Variant: actionbutton.Secondary,
		OnClick: func(Event) { st.modal.Close() },
	}
	body := html.Div().Set(clsModalBody.AsAttr()).Child(
		html.Label().Text(lang.Translate(textTargetPrompt).String()),
		inp,
		html.Div().Set(clsModalActions.AsAttr()).Child(saveBtn.Render(), cancelBtn.Render()),
	)
	st.modal = &modaldialog.ModalDialog{
		Title:     textChangeTarget,
		HideClose: true,
		Content:   body,
	}
}

func (st *screenState) menuForRow(it model.Item) *rowmenu.RowMenu {
	cat := st.findCatalogItem(it.ID)
	var actions []rowmenu.Item
	actions = append(actions, rowmenu.Item{
		Label: textRefreshNow,
		Pick:  func() { st.openReport(it.ID, true) },
	})
	if cat != nil && cat.HasTarget {
		actions = append(actions, rowmenu.Item{
			Label: textChangeTarget,
			Pick: func() {
				st.modalCode = it.ID
				st.modalValue.Set(fmt.Sprintf("%.0f", cat.TargetValue))
				st.modal.Open()
			},
		})
	}
	idx := st.indexInAll(it.ID)
	if idx > 0 {
		actions = append(actions, rowmenu.Item{
			Label: textMoveUp,
			Pick:  func() { st.swapPriority(idx, idx-1) },
		})
	}
	if idx >= 0 && idx < len(st.allItems)-1 {
		actions = append(actions, rowmenu.Item{
			Label: textMoveDown,
			Pick:  func() { st.swapPriority(idx, idx+1) },
		})
	}
	actions = append(actions, rowmenu.Item{
		Label: textHideReport,
		Pick:  func() { st.hideWithUndo(it.ID) },
	})
	return &rowmenu.RowMenu{Items: actions}
}

func (st *screenState) notifyError(err error) {
	if st.notifier != nil {
		st.notifier.Notify(msgtype.Error, view.ErrorMessage(err), view.Auto())
	}
}

func (st *screenState) loadCatalog() {
	var rows businessreports.ReportCatalogList
	op := router.Operation{Module: businessreports.ModelName, Entity: businessreports.ReportCatalogModel.Name, Action: model.Read}
	st.caller.Call(op, &crud.ReadArgs{Filter: &businessreports.ReportCatalog{}}, &rows, func(err error) {
		if err != nil {
			st.notifyError(err)
			return
		}
		for _, r := range rows {
			r.Title, r.Subtitle, r.Badge = businessreports.TranslateLabels(r.Title), businessreports.TranslateLabels(r.Subtitle), businessreports.TranslateLabels(r.Badge)
		}
		st.allItems = rows
		st.longList.Set(len(rows) >= searchThreshold)
		st.applyFilter()
		if st.selected.Get() == "" && len(st.filteredItems) > 0 {
			first := st.filteredItems[0].ReportCode
			st.selected.Set(first)
			st.openReport(first, false)
		}
	})
}

func (st *screenState) applyFilter() {
	st.filteredItems = nil
	var listItems []model.Item
	for _, r := range st.allItems {
		if st.searchTerm != "" {
			hay := fmt.Convert(r.Title + " " + r.Subtitle + " " + r.Badge).ToLower().String()
			if !containsSub(hay, st.searchTerm) {
				continue
			}
		}
		st.filteredItems = append(st.filteredItems, r)
		listItems = append(listItems, model.Item{
			ID:          r.ReportCode,
			Label:       r.Title,
			Description: r.Badge,
		})
	}
	st.list.SetItems(listItems)
	st.updateCounter()
}

func (st *screenState) updateCounter() {
	pos := 0
	sel := st.selected.Get()
	for i, r := range st.filteredItems {
		if r.ReportCode == sel {
			pos = i + 1
			break
		}
	}
	st.countText.Set(fmt.Sprintf("%d / %d", pos, len(st.filteredItems)))
}

func (st *screenState) openReport(code string, forceRefresh bool) {
	st.selected.Set(code)
	st.updateCounter()
	daily := code == businessreports.ReportDailySettlement
	if daily && !st.isDaily.Get() {
		st.loadSettlementDays()
	}
	st.isDaily.Set(daily)
	st.openSeq++
	seq := st.openSeq
	var rows businessreports.ReportDocumentList
	op := router.Operation{Module: businessreports.ModelName, Entity: businessreports.ReportDocumentModel.Name, Action: model.Read}
	filter := &businessreports.ReportDocument{
		ReportCode:   code,
		PeriodKind:   st.period,
		ForceRefresh: forceRefresh,
	}
	if daily {
		filter.PeriodKind, filter.IsoDate, filter.StaffId = "", st.day, st.staffID
	}
	st.caller.Call(op, &crud.ReadArgs{Filter: filter}, &rows, func(err error) {
		if err != nil {
			st.notifyError(err)
			return
		}
		if seq != st.openSeq {
			return // ya se eligió otro informe, día o profesional
		}
		if len(rows) == 0 || rows[0] == nil {
			st.notifyError(businessreports.ErrUnknownReport)
			return
		}
		res := rows[0]
		cacheKey := code + "|" + res.PeriodKey + "|" + res.DocJson
		if !forceRefresh {
			if cached, ok := st.findDocCache(cacheKey); ok {
				st.showRendered(cached)
				return
			}
		}
		var doc document.Doc
		if err := json.Decode([]byte(res.DocJson), &doc); err != nil {
			st.notifyError(err)
			return
		}
		businessreports.TranslateDocument(&doc)
		st.currentDoc = &doc
		st.currentKey = cacheKey
		st.renderDocToViewer(&doc, cacheKey)
	})
}

// loadSettlementDays llena los días con atenciones cada vez que se entra al cierre diario: hoy cambia durante el día.
func (st *screenState) loadSettlementDays() {
	var rows businessreports.SettlementDayList
	op := router.Operation{Module: businessreports.ModelName, Entity: businessreports.SettlementDayModel.Name, Action: model.Read}
	st.caller.Call(op, &crud.ReadArgs{Filter: &businessreports.SettlementDay{}}, &rows, func(err error) {
		if err != nil {
			st.notifyError(err)
			return
		}
		var options []selectsearch.SsOption
		for _, r := range rows {
			label := r.IsoDate
			if at, err := st.zone.At(r.IsoDate, 0); err == nil {
				label = st.zone.DayText(at)
			}
			options = append(options, selectsearch.SsOption{ID: r.IsoDate, Label: label, Description: fmt.Sprintf("%d", r.Attended)})
		}
		st.dayPicker.SetOptions(options)
		if st.day == "" && len(rows) > 0 {
			st.day = rows[0].IsoDate
		}
		st.dayPicker.Select(st.day)
		st.loadSettlementStaff()
	})
}

func (st *screenState) loadSettlementStaff() {
	day := st.day
	var rows businessreports.SettlementStaffList
	op := router.Operation{Module: businessreports.ModelName, Entity: businessreports.SettlementStaffModel.Name, Action: model.Read}
	st.caller.Call(op, &crud.ReadArgs{Filter: &businessreports.SettlementStaff{IsoDate: day}}, &rows, func(err error) {
		if err != nil {
			st.notifyError(err)
			return
		}
		if day != st.day {
			return
		}
		var options []selectsearch.SsOption
		for _, r := range rows {
			options = append(options, selectsearch.SsOption{ID: r.StaffId, Label: r.Name, Description: fmt.Sprintf("%d", r.Attended)})
		}
		st.staffPicker.SetOptions(options)
		st.staffPicker.Select(st.staffID)
	})
}

func (st *screenState) renderDocToViewer(doc *document.Doc, cacheKey string) {
	if st.renderer == nil {
		return
	}
	st.drawSeq++
	seq := st.drawSeq
	st.renderer.Render(doc, func(out document.Rendered, err error) {
		if err != nil {
			st.notifyError(err)
			return
		}
		if seq != st.drawSeq {
			return
		}
		st.putDocCache(cacheKey, out)
		st.showRendered(out)
	})
}

func (st *screenState) showRendered(out document.Rendered) {
	// D12 + D14: visor propio en Hoja Carta sin título repetido ni extensión PDF de Chrome.
	switch out.Format {
	case document.FormatHTML:
		st.viewer.Show(mediaviewer.HTML("", out.Bytes))
	case document.FormatPDF:
		st.viewer.Show(mediaviewer.PDF("", out.Bytes))
	}
}

func (st *screenState) findDocCache(key string) (document.Rendered, bool) {
	for _, e := range st.docCache {
		if e.key == key {
			return e.rendered, true
		}
	}
	return document.Rendered{}, false
}

func (st *screenState) putDocCache(key string, out document.Rendered) {
	for i := range st.docCache {
		if st.docCache[i].key == key {
			st.docCache[i].rendered = out
			return
		}
	}
	st.docCache = append(st.docCache, docCacheEntry{key: key, rendered: out})
}

func (st *screenState) findCatalogItem(code string) *businessreports.ReportCatalog {
	for _, r := range st.allItems {
		if r.ReportCode == code {
			return r
		}
	}
	return nil
}

func (st *screenState) indexInAll(code string) int {
	for i, r := range st.allItems {
		if r.ReportCode == code {
			return i
		}
	}
	return -1
}

func (st *screenState) upsertSetting(cat *businessreports.ReportCatalog, priority int64, hidden bool, target float64, done func()) {
	if cat.SettingId == "" {
		op := router.Operation{Module: businessreports.ModelName, Entity: businessreports.ReportSettingModel.Name, Action: model.Create}
		rec := &businessreports.ReportSetting{
			ReportCode:  cat.ReportCode,
			Priority:    priority,
			Hidden:      hidden,
			TargetValue: target,
		}
		st.caller.Call(op, &crud.CreateArgs{Records: []model.Model{rec}}, nil, func(error) {
			if done != nil {
				done()
			}
		})
		return
	}
	op := router.Operation{Module: businessreports.ModelName, Entity: businessreports.ReportSettingModel.Name, Action: model.Update}
	rec := &businessreports.ReportSetting{
		Id:          cat.SettingId,
		Priority:    priority,
		Hidden:      hidden,
		TargetValue: target,
	}
	fields := []string{
		businessreports.ReportSetting_.Priority,
		businessreports.ReportSetting_.Hidden,
	}
	if target > 0 {
		fields = append(fields, businessreports.ReportSetting_.TargetValue)
	}
	st.caller.Call(op, &crud.UpdateArgs{IDs: []string{cat.SettingId}, Fields: fields, Record: rec}, nil, func(error) {
		if done != nil {
			done()
		}
	})
}

func (st *screenState) swapPriority(i, j int) {
	if i < 0 || j < 0 || i >= len(st.allItems) || j >= len(st.allItems) {
		return
	}
	a, b := st.allItems[i], st.allItems[j]
	pA, pB := int64(j+1), int64(i+1)
	st.upsertSetting(a, pA, a.Hidden, a.TargetValue, func() {
		st.upsertSetting(b, pB, b.Hidden, b.TargetValue, func() {
			st.loadCatalog()
		})
	})
}

func (st *screenState) saveTargetValue(code, raw string) {
	cat := st.findCatalogItem(code)
	if cat == nil {
		return
	}
	val, err := fmt.Convert(raw).Float64()
	if err != nil || val <= 0 {
		return
	}
	st.upsertSetting(cat, cat.Priority, cat.Hidden, val, func() {
		st.docCache = nil
		st.loadCatalog()
		if st.selected.Get() == code {
			st.openReport(code, true)
		}
	})
}

func (st *screenState) hideWithUndo(code string) {
	cat := st.findCatalogItem(code)
	if cat == nil {
		return
	}
	prev := append([]*businessreports.ReportCatalog(nil), st.allItems...)
	var remaining []*businessreports.ReportCatalog
	for _, r := range st.allItems {
		if r.ReportCode != code {
			remaining = append(remaining, r)
		}
	}
	st.allItems = remaining
	st.applyFilter()
	st.undo.Queue(textReportHidden,
		func() {
			st.upsertSetting(cat, cat.Priority, true, cat.TargetValue, func() {
				st.loadCatalog()
			})
		},
		func() {
			st.allItems = prev
			st.applyFilter()
		},
	)
}

func containsSub(s, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	if len(s) < len(sub) {
		return false
	}
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
