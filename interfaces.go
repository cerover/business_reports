package businessreports

import (
	"webtyp.com/document"
	"webtyp.com/time"
)

// AttendanceReader entrega totales de reservas y asistencia desde el módulo dueño de la agenda, con tipos planos (D4).
// Ningún módulo importa a otro: la aplicación inyecta su módulo de agenda en Deps.Attendance.
type AttendanceReader interface {
	// AttendanceByYear devuelve, por cada año con registros en el rango, citas agendadas, atendidas y perdidas sin aviso.
	AttendanceByYear(tenantID string, from, to time.Unix) (years []int64, scheduled, attended, missed []int64, err error)
	// AttendanceByGroup agrupa citas por especialidad o categoría para detectar dónde se pierden más horas.
	AttendanceByGroup(tenantID string, from, to time.Unix) (groups []string, scheduled, attended, missed []int64, err error)
}

// ServiceDemandReader entrega la demanda y duración promedio por servicio o prestación.
type ServiceDemandReader interface {
	DemandByService(tenantID string, from, to time.Unix) (names []string, counts []int64, avgMinutes []int64, err error)
}

// TeamWorkloadReader entrega las citas de cada integrante del equipo y las horas que sumaron las atendidas.
type TeamWorkloadReader interface {
	WorkloadByMember(tenantID string, from, to time.Unix) (names, areas []string, scheduled, attended []int64, attendedHours []float64, err error)
}

// CommunityReader entrega cuántas personas distintas se atendieron, cuántas son nuevas, cuántas vuelven y la edad de
// cada una (solo de quien tiene fecha de nacimiento).
type CommunityReader interface {
	CommunitySummary(tenantID string, from, to time.Unix) (uniquePeople, newPeople, returningPeople int64, ages []int64, err error)
}

// FinanceReader es opcional: cuando una organización registra cobros o aportes, habilita el informe de sostenibilidad.
type FinanceReader interface {
	RevenueByPeriod(tenantID string, from, to time.Unix) (labels []string, totals []float64, currency string, err error)
}

// CustomReportReader permite que una aplicación o rubro registre informes adicionales sin modificar este módulo.
type CustomReportReader interface {
	CustomReportMeta() (codes, titles, subtitles, badges []string)
	BuildCustomReport(tenantID, code, periodKind string, from, to time.Unix) (*document.Doc, error)
}

// DailySettlementReader entrega las atenciones de un día para la hoja diaria de cada profesional (D13, P13).
type DailySettlementReader interface {
	// DailyActivityDays son los días ("AAAA-MM-DD") con atenciones y cuántas, el más reciente primero.
	DailyActivityDays(tenantID string, from, to time.Unix) (isoDates []string, attendedCounts []int64, err error)
	// DailySettlementVisits son las atenciones del día por hora; staffID vacío = las de todos. amounts[i] = 0 cuando la
	// atención no tiene valor registrado.
	DailySettlementVisits(tenantID, isoDate, staffID string) (hours, patients, services, staffIDs, staffNames []string, amounts []float64, currency string, err error)
}
