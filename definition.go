//go:generate definitionc

package businessreports

import (
	"webtyp.com/input"
	"webtyp.com/model"
)

// Perfiles de organización: ajustan el orden por defecto, las metas sugeridas y el lenguaje de las recomendaciones.
const (
	ProfileCommunityClinic = "community_clinic" // clínica o centro comunitario sin fines de lucro
	ProfilePrivateClinic   = "private_clinic"   // clínica o consulta privada
	ProfileServiceBusiness = "service_business" // negocio general de servicios con agenda
)

// Períodos seleccionables en la pantalla (D8).
const (
	PeriodRecentYears = "recent_years" // últimos años comparados año a año
	PeriodLastYear    = "last_year"    // año calendario anterior completo (cerrado)
	PeriodCurrentYear = "current_year" // año en curso comparado contra los mismos meses del año anterior
)

// Códigos estables de los informes integrados (D6).
const (
	ReportDailySettlement = "daily_settlement" // 1. Cierre diario por profesional (atenciones, servicios y recaudación)
	ReportGeneralSummary  = "general_summary"  // 1. Resumen general: ¿Cómo vamos?
	ReportMissedHours     = "missed_hours"     // 2. Horas perdidas e inasistencias
	ReportCommunityDemand = "community_demand" // 3. Servicios que más pide la comunidad
	ReportTeamWorkload    = "team_workload"    // 4. Carga y horas del equipo
	ReportCommunityReach  = "community_reach"  // 5. A quiénes estamos ayudando
	ReportSustainability  = "sustainability"   // 6. Sostenibilidad e ingresos (opcional, solo si Finance != nil)
)

// Definition es la declaración del módulo que cada aplicación lista en config.App.Modules.
var Definition = model.ModuleDefinition{
	Name: "business_reports",
	Entities: []model.Definition{
		ReportSettingModel,
		ReportSnapshotModel,
		ReportCatalogModel,
		ReportDocumentModel,
		SettlementDayModel,
		SettlementStaffModel,
	},
	Industries: model.AnyIndustry(),
	Uses:       []model.ModuleUse{model.ManagesEverything, model.ReadsOnly},
}

// ReportSettingModel guarda el orden de prioridad, la visibilidad y la meta opcional de cada informe por tenant (D2, D11).
var ReportSettingModel = model.Definition{
	Name:  "business_report_setting",
	Allow: model.Create | model.Read | model.Update,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "report_code", Type: model.Text(), NotNull: true, Item: model.ItemLabel},
		{Name: "priority", Type: input.Number(), Label: "Priority"},
		{Name: "hidden", Type: input.Checkbox(), Label: "Hidden"},
		{Name: "target_value", Type: input.Decimal(), Label: "Target"},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
	Indexes: []model.Index{{Fields: []string{"tenant_id", "report_code"}, Unique: true}},
}

// ReportSnapshotModel almacena el *document.Doc serializado en JSON para no recalcular períodos cerrados ni el día actual (D7).
var ReportSnapshotModel = model.Definition{
	Name:  "business_report_snapshot",
	Allow: model.Read,
	Rules: model.Rules{Read: model.HaveNoBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "report_code", Type: model.Text(), NotNull: true},
		{Name: "period_key", Type: model.Text(), NotNull: true},
		{Name: "is_closed", Type: model.Bool()},
		{Name: "generated_day", Type: model.Text(), NotNull: true},
		{Name: "doc_json", Type: model.Text(), NotNull: true},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
	Indexes: []model.Index{{Fields: []string{"tenant_id", "report_code", "period_key"}, Unique: true}},
}

// ReportCatalogModel es la lista ordenada de informes disponibles para la pantalla (solo lectura).
var ReportCatalogModel = model.Definition{
	Name:  "report_catalog",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "include_hidden", Type: model.Bool(), OmitEmpty: true}, // filtro
		{Name: "setting_id", Type: model.Text(), OmitEmpty: true},
		{Name: "report_code", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "title", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel},
		{Name: "subtitle", Type: model.Text(), OmitEmpty: true, Item: model.ItemDescription},
		{Name: "badge", Type: model.Text(), OmitEmpty: true, Item: model.ItemBadge},
		{Name: "priority", Type: model.Int(), OmitEmpty: true},
		{Name: "hidden", Type: model.Bool(), OmitEmpty: true},
		{Name: "has_target", Type: model.Bool(), OmitEmpty: true},
		{Name: "target_value", Type: model.Float(), OmitEmpty: true},
		{Name: "target_unit", Type: model.Text(), OmitEmpty: true},
	},
}

// ReportDocumentModel devuelve el *document.Doc (en JSON tipado) de un informe y período, usando caché si corresponde (D5, D7).
var ReportDocumentModel = model.Definition{
	Name:  "report_document",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "report_code", Type: model.Text(), OmitEmpty: true},   // filtro
		{Name: "period_kind", Type: model.Text(), OmitEmpty: true},   // filtro: recent_years | last_year | current_year
		{Name: "iso_date", Type: model.Text(), OmitEmpty: true},      // filtro del cierre diario: "AAAA-MM-DD"; vacío = hoy
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true},      // filtro del cierre diario: vacío = todos los profesionales
		{Name: "force_refresh", Type: model.Bool(), OmitEmpty: true}, // filtro: true recalcula aunque exista caché
		{Name: "period_key", Type: model.Text(), OmitEmpty: true},
		{Name: "is_closed", Type: model.Bool(), OmitEmpty: true},
		{Name: "from_cache", Type: model.Bool(), OmitEmpty: true},
		{Name: "generated_day", Type: model.Text(), OmitEmpty: true},
		{Name: "doc_json", Type: model.Text(), OmitEmpty: true},
	},
}

// SettlementDayModel son los días con atenciones que se pueden elegir en el cierre diario (P13).
var SettlementDayModel = model.Definition{
	Name:  "settlement_day",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "iso_date", Type: model.Text(), OmitEmpty: true, DB: &model.FieldDB{PK: true}},
		{Name: "attended", Type: model.Int(), OmitEmpty: true},
	},
}

// SettlementStaffModel son los profesionales que atendieron el día pedido (P13).
var SettlementStaffModel = model.Definition{
	Name:  "settlement_staff",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "iso_date", Type: model.Text(), OmitEmpty: true}, // filtro
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true, DB: &model.FieldDB{PK: true}},
		{Name: "name", Type: model.Text(), OmitEmpty: true},
		{Name: "attended", Type: model.Int(), OmitEmpty: true},
	},
}
