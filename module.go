package businessreports

import (
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/time"
)

// Deps agrupa las dependencias que la aplicación inyecta al construir el módulo.
// Cada lector de datos es opcional: si es nil, los informes que dependen solo de él no aparecen en el catálogo (D2, D4).
type Deps struct {
	IDs       model.IDGenerator // requerido
	TenantID  string            // requerido
	Zone      time.Zone         // requerido: zona horaria del establecimiento para cortes de año y día
	Publisher events.Publisher  // opcional
	Profile   string            // opcional: ProfileCommunityClinic (por defecto), ProfilePrivateClinic o ProfileServiceBusiness

	Attendance      AttendanceReader      // opcional: citas y asistencia
	Services        ServiceDemandReader   // opcional: demanda y duración de servicios
	Team            TeamWorkloadReader    // opcional: carga y horas del equipo
	Community       CommunityReader       // opcional: personas únicas, edades y sectores
	Finance         FinanceReader         // opcional: aportes o ingresos por período
	DailySettlement DailySettlementReader // opcional: cierre diario por profesional (D13)
	Custom          CustomReportReader    // opcional: informes adicionales propios del negocio

	// Now permite inyectar el reloj en pruebas o demos deterministas; si es nil usa time.NowUnix.
	Now func() time.Unix
}

// Module gestiona la configuración, generación y caché de informes de gestión tipados.
type Module struct {
	db       *orm.DB
	ids      model.IDGenerator
	tenantID string
	zone     time.Zone
	pub      events.Publisher
	profile  string

	attendance      AttendanceReader
	services        ServiceDemandReader
	team            TeamWorkloadReader
	community       CommunityReader
	finance         FinanceReader
	dailySettlement DailySettlementReader
	custom          CustomReportReader
	nowFn           func() time.Unix
}

var _ crud.Module = (*Module)(nil)

// New construye el módulo business_reports validando sus dependencias obligatorias.
//
// Ejemplo: mod, err := businessreports.New(db, businessreports.Deps{IDs: ids, TenantID: "demo", Zone: zone, Attendance: booking})
func New(db *orm.DB, deps Deps) (*Module, error) {
	if deps.IDs == nil {
		return nil, errMissingIDs
	}
	if deps.TenantID == "" {
		return nil, errMissingTenant
	}
	if deps.Zone.Name() == "" {
		return nil, errMissingZone
	}
	profile := deps.Profile
	if profile == "" {
		profile = ProfileCommunityClinic
	}
	nowFn := deps.Now
	if nowFn == nil {
		nowFn = time.NowUnix
	}
	return &Module{
		db:              db,
		ids:             deps.IDs,
		tenantID:        deps.TenantID,
		zone:            deps.Zone,
		pub:             deps.Publisher,
		profile:         profile,
		attendance:      deps.Attendance,
		services:        deps.Services,
		team:            deps.Team,
		community:       deps.Community,
		finance:         deps.Finance,
		dailySettlement: deps.DailySettlement,
		custom:          deps.Custom,
		nowFn:           nowFn,
	}, nil
}

// nowUnix devuelve el instante actual usando el reloj inyectado o el del sistema.
func (m *Module) nowUnix() time.Unix {
	return m.nowFn()
}

// todayISO devuelve la fecha local de hoy en formato AAAA-MM-DD.
func (m *Module) todayISO() string {
	return m.zone.Date(m.nowUnix())
}
