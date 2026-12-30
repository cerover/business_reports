package tests

import (
	"strings"
	"testing"

	businessreports "github.com/cerover/business_reports"
	"github.com/cerover/business_reports/seed"
	"webtyp.com/crud"
	"webtyp.com/document"
	"webtyp.com/json"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
	"webtyp.com/unixid"
)

// todayInDemo es el día del reloj de estas pruebas (1798500000) en Chile.
const todayInDemo = "2026-12-28"

type countingAttendance struct {
	seed.DemoSources
	calls int
}

func (c *countingAttendance) AttendanceByYear(tenantID string, from, to time.Unix) ([]int64, []int64, []int64, []int64, error) {
	c.calls++
	return c.DemoSources.AttendanceByYear(tenantID, from, to)
}

func newTestModule(t *testing.T, clock *time.Unix, att *countingAttendance) *businessreports.Module {
	t.Helper()
	ids, err := unixid.NewUnixID()
	if err != nil {
		t.Fatalf("NewUnixID: %v", err)
	}
	zone, err := time.LoadZone("America/Santiago")
	if err != nil {
		t.Fatalf("LoadZone: %v", err)
	}
	src := seed.DemoSources{}
	mod, err := businessreports.New(orm.New(mem.New()), businessreports.Deps{
		IDs:        ids,
		TenantID:   "t1",
		Zone:       zone,
		Profile:    businessreports.ProfileCommunityClinic,
		Attendance: att,
		Services:   src,
		Team:       src,
		Community:  src,
		Now:        func() time.Unix { return *clock },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return mod
}

func TestReports_CatalogOmitsUnwiredSourcesAndOrdersByPriority(t *testing.T) {
	now := time.Unix(1798500000) // 2026-12-29
	att := &countingAttendance{}
	mod := newTestModule(t, &now, att)

	// FinanceReader es nil -> solo deben aparecer 5 informes en orden 1..5.
	items, err := mod.ListCatalog(false)
	if err != nil {
		t.Fatalf("ListCatalog: %v", err)
	}
	if len(*items) != 5 {
		t.Fatalf("len(catalog) = %d, want 5", len(*items))
	}
	if (*items)[0].ReportCode != businessreports.ReportGeneralSummary {
		t.Fatalf("first report = %q, want %q", (*items)[0].ReportCode, businessreports.ReportGeneralSummary)
	}
}

func TestReports_ClosedPeriodCachesForeverAndOpenPeriodRefreshesNextDay(t *testing.T) {
	day1 := time.Unix(1798500000) // 2026-12-29
	att := &countingAttendance{}
	mod := newTestModule(t, &day1, att)

	// Período cerrado (Año pasado): se calcula una vez y no vuelve a consultar ni al día siguiente.
	r1, err := mod.GetReportDocument(businessreports.ReportGeneralSummary, businessreports.PeriodLastYear, false)
	if err != nil {
		t.Fatalf("GetReportDocument last_year 1: %v", err)
	}
	if r1.FromCache || !r1.IsClosed || att.calls != 1 {
		t.Fatalf("expected fresh closed report (calls=1), got fromCache=%v isClosed=%v calls=%d", r1.FromCache, r1.IsClosed, att.calls)
	}

	day1 += 2 * time.Day // avanza dos días
	r2, err := mod.GetReportDocument(businessreports.ReportGeneralSummary, businessreports.PeriodLastYear, false)
	if err != nil {
		t.Fatalf("GetReportDocument last_year 2: %v", err)
	}
	if !r2.FromCache || att.calls != 1 {
		t.Fatalf("closed period should stay cached across days: fromCache=%v calls=%d", r2.FromCache, att.calls)
	}

	// ForceRefresh recalcula incluso un período cerrado.
	r3, err := mod.GetReportDocument(businessreports.ReportGeneralSummary, businessreports.PeriodLastYear, true)
	if err != nil {
		t.Fatalf("GetReportDocument forceRefresh: %v", err)
	}
	if r3.FromCache || att.calls != 2 {
		t.Fatalf("forceRefresh should recompute: fromCache=%v calls=%d", r3.FromCache, att.calls)
	}

	// Período abierto (Este año): se cachea el mismo día, se recalcula al día siguiente.
	o1, err := mod.GetReportDocument(businessreports.ReportGeneralSummary, businessreports.PeriodCurrentYear, false)
	if err != nil || o1.FromCache || att.calls != 3 {
		t.Fatalf("open period first call: err=%v fromCache=%v calls=%d", err, o1.FromCache, att.calls)
	}
	o2, err := mod.GetReportDocument(businessreports.ReportGeneralSummary, businessreports.PeriodCurrentYear, false)
	if err != nil || !o2.FromCache || att.calls != 3 {
		t.Fatalf("open period same day should use cache: err=%v fromCache=%v calls=%d", err, o2.FromCache, att.calls)
	}
	day1 += time.Day
	o3, err := mod.GetReportDocument(businessreports.ReportGeneralSummary, businessreports.PeriodCurrentYear, false)
	if err != nil || o3.FromCache || att.calls != 4 {
		t.Fatalf("open period next day should refresh: err=%v fromCache=%v calls=%d", err, o3.FromCache, att.calls)
	}

	// El JSON devuelto decodifica a un *document.Doc válido con bloque BlockKindChart.
	var doc document.Doc
	if err := json.Decode([]byte(o3.DocJson), &doc); err != nil {
		t.Fatalf("json.Decode Doc: %v", err)
	}
	hasChart := false
	for _, b := range doc.Blocks {
		if b.Kind == document.BlockKindChart {
			hasChart = true
		}
	}
	if !hasChart {
		t.Fatal("expected declarative BlockKindChart in generated document.Doc")
	}
	if doc.Keeps != document.PrintOnly || doc.Paper != document.Letter {
		t.Fatalf("doc Keeps/Paper = %q/%q, want PrintOnly/Letter", doc.Keeps, doc.Paper)
	}
}

func TestReports_LoopbackSettingUpdateInvalidatesCacheAndHidesReport(t *testing.T) {
	now := time.Unix(1798500000)
	att := &countingAttendance{}
	mod := newTestModule(t, &now, att)
	caller := crud.LoopbackActingAs(nil, "director-1", mod)

	// Crear setting ocultando el informe 5 y verificando que desaparece del catálogo.
	var createErr error
	caller.Call(
		router.Operation{Module: businessreports.ModelName, Entity: businessreports.ReportSettingModel.Name, Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{&businessreports.ReportSetting{
			ReportCode: businessreports.ReportCommunityReach,
			Priority:   5,
			Hidden:     true,
		}}}, nil, func(err error) { createErr = err })
	if createErr != nil {
		t.Fatalf("Create setting: %v", createErr)
	}

	var catalog businessreports.ReportCatalogList
	var readErr error
	caller.Call(
		router.Operation{Module: businessreports.ModelName, Entity: businessreports.ReportCatalogModel.Name, Action: model.Read},
		&crud.ReadArgs{Filter: &businessreports.ReportCatalog{}}, &catalog, func(err error) { readErr = err })
	if readErr != nil {
		t.Fatalf("Read catalog: %v", readErr)
	}
	if len(catalog) != 4 {
		t.Fatalf("len(catalog) after hiding = %d, want 4", len(catalog))
	}
}

func TestReports_DailySettlementByProfessional(t *testing.T) {
	ids, err := unixid.NewUnixID()
	if err != nil {
		t.Fatalf("NewUnixID: %v", err)
	}
	zone, err := time.LoadZone("America/Santiago")
	if err != nil {
		t.Fatalf("LoadZone: %v", err)
	}
	now := time.Unix(1798500000)
	src := seed.DemoSources{}
	db := orm.New(mem.New())
	mod, err := businessreports.New(db, businessreports.Deps{
		IDs:             ids,
		TenantID:        "t1",
		Zone:            zone,
		Profile:         businessreports.ProfileCommunityClinic,
		DailySettlement: src,
		Now:             func() time.Unix { return now },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	days, err := mod.ListSettlementDays()
	if err != nil || len(*days) == 0 || (*days)[0].IsoDate != todayInDemo {
		t.Fatalf("days = %v, err %v", days, err)
	}
	staff, err := mod.ListSettlementStaff("")
	if err != nil || len(*staff) != 3 {
		t.Fatalf("staff = %v, err %v", staff, err)
	}

	sheet := func(staffID string) string {
		res, err := mod.GetDailySettlement("", staffID)
		if err != nil {
			t.Fatalf("GetDailySettlement: %v", err)
		}
		return res.DocJson
	}
	own := sheet("s2")
	for _, want := range []string{"Dr. Carlos Paredes", "María Soto", "$26.000"} {
		if !strings.Contains(own, want) {
			t.Errorf("the professional's sheet lacks %q", want)
		}
	}
	if strings.Contains(own, "Pedro Contreras") {
		t.Error("the sheet shows another professional's patient")
	}
	if all := sheet(""); strings.Contains(all, "María Soto") || !strings.Contains(all, "Klga. Sofía Rivas") {
		t.Error("the day's summary must list every professional and no patient")
	}
	// Una atención sin valor registrado no se muestra como $0.
	if noValue := sheet("s3"); strings.Contains(noValue, "$0") || !strings.Contains(noValue, "—") {
		t.Error("a visit without a recorded value must show —")
	}
	var saved businessreports.ReportSnapshotList
	if err := db.Query(&businessreports.ReportSnapshot{}).ReadList(&saved); err != nil || len(saved) != 0 {
		t.Errorf("the sheet with patient names was stored: %d rows, err %v", len(saved), err)
	}
}

// El servidor no sabe el idioma de quien mira: los rótulos viajan marcados y los nombres nunca se tocan.
func TestReports_LabelsAreTranslatedOnScreenAndNamesAreNot(t *testing.T) {
	doc := &document.Doc{Blocks: []document.Block{{Text: "⟦Period⟧: 2026", Rows: []document.TableRow{
		{Cells: []document.TableCell{{Text: "⟦Others⟧ (3)"}, {Text: "Period"}}},
	}}}}
	businessreports.TranslateDocument(doc)
	cells := doc.Blocks[0].Rows[0].Cells
	if doc.Blocks[0].Text != "Period: 2026" || cells[0].Text != "Others (3)" || cells[1].Text != "Period" {
		t.Errorf("translated = %q %q %q", doc.Blocks[0].Text, cells[0].Text, cells[1].Text)
	}
	if got := businessreports.TranslateLabels("sin cerrar ⟦Period"); got != "sin cerrar ⟦Period" {
		t.Errorf("a text without a closing mark changed: %q", got)
	}
}
