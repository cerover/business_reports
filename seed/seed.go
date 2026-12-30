package seed

import (
	businessreports "github.com/cerover/business_reports"
	"webtyp.com/fmt"
	"webtyp.com/time"
)

// DemoSources provee datos ficticios multi-año (2024–2026) para la demo autónoma del módulo, sin ningún dato real.
type DemoSources struct{}

func (DemoSources) AttendanceByYear(tenantID string, from, to time.Unix) ([]int64, []int64, []int64, []int64, error) {
	return []int64{2024, 2025, 2026},
		[]int64{11570, 12810, 14020},
		[]int64{8910, 10120, 11340},
		[]int64{2660, 2690, 2680}, nil
}

func (DemoSources) AttendanceByGroup(tenantID string, from, to time.Unix) ([]string, []int64, []int64, []int64, error) {
	return []string{
			"Medicina general", "Odontología", "Kinesiología", "Oftalmología",
			"Pediatría", "Gastroenterología", "Traumatología", "Nutrición", "Psicología",
		},
		[]int64{3400, 2950, 2100, 1450, 1320, 980, 820, 560, 440},
		[]int64{2680, 2310, 1740, 1210, 1090, 830, 680, 450, 350},
		[]int64{720, 640, 360, 240, 230, 150, 140, 110, 90}, nil
}

func (DemoSources) DemandByService(tenantID string, from, to time.Unix) ([]string, []int64, []int64, error) {
	return []string{
			"Consulta medicina general", "Control dental", "Sesión kinesiología",
			"Evaluación dental", "Control pediátrico", "Consulta oftalmología",
			"Panendoscopía", "Consulta traumatología", "Control nutricional", "Consulta psicología",
		},
		[]int64{2680, 1420, 1310, 890, 860, 740, 520, 480, 310, 260},
		[]int64{20, 30, 45, 30, 25, 20, 40, 25, 30, 45}, nil
}

func (DemoSources) WorkloadByMember(tenantID string, from, to time.Unix) ([]string, []string, []int64, []int64, []float64, error) {
	return []string{
			"Dra. Elena Morales", "Dr. Carlos Paredes", "Klga. Sofía Rivas",
			"Dra. Paula Campos", "Dr. Jorge Fuentes", "Dr. Andrés Vega",
			"Dra. Lucía Herrera", "Nut. Marta Silva", "Ps. Diego Soto",
		},
		[]string{
			"Medicina general", "Odontología", "Kinesiología",
			"Pediatría", "Oftalmología", "Gastroenterología",
			"Traumatología", "Nutrición", "Psicología",
		},
		[]int64{1820, 1650, 1480, 1320, 1180, 980, 820, 560, 440},
		[]int64{1510, 1340, 1260, 1090, 990, 830, 680, 450, 350},
		[]float64{620, 580, 640, 480, 420, 380, 340, 260, 240}, nil
}

func (DemoSources) CommunitySummary(tenantID string, from, to time.Unix) (int64, int64, int64, []int64, error) {
	var ages []int64
	for _, band := range []struct{ age, people int64 }{{7, 720}, {22, 640}, {45, 1680}, {71, 1780}} {
		for i := int64(0); i < band.people; i++ {
			ages = append(ages, band.age)
		}
	}
	return 4820, 1540, 3280, ages, nil
}

var (
	_ businessreports.AttendanceReader    = DemoSources{}
	_ businessreports.ServiceDemandReader = DemoSources{}
	_ businessreports.TeamWorkloadReader  = DemoSources{}
	_ businessreports.CommunityReader     = DemoSources{}
)

// DailyActivityDays: los últimos cinco días del rango tienen atenciones.
func (DemoSources) DailyActivityDays(tenantID string, from, to time.Unix) (days []string, counts []int64, err error) {
	for i := time.Unix(1); i <= 5; i++ {
		y, mo, d, _, _, _ := time.CivilUTC(to - i*time.Day)
		days, counts = append(days, fmt.Sprintf("%04d-%02d-%02d", y, mo, d)), append(counts, int64(len(demoVisits)))
	}
	return days, counts, nil
}

// demoVisits: un caso por estado de la hoja (dos servicios, un servicio con dos valores, una atención sin valor).
var demoVisits = []struct {
	hour, patient, service, staffID, staff string
	amount                                 float64
}{
	{"09:00", "María Soto", "Evaluación dental", "s2", "Dr. Carlos Paredes", 10000},
	{"09:10", "Pedro Contreras", "Consulta medicina general", "s1", "Dra. Elena Morales", 8000},
	{"09:30", "Juan Riquelme", "Control dental", "s2", "Dr. Carlos Paredes", 8000},
	{"10:00", "Rosa Muñoz", "Control dental", "s2", "Dr. Carlos Paredes", 8000},
	{"10:20", "Carmen Figueroa", "Consulta medicina general", "s1", "Dra. Elena Morales", 5000},
	{"11:00", "Luis Alarcón", "Sesión kinesiología", "s3", "Klga. Sofía Rivas", 0},
}

func (DemoSources) DailySettlementVisits(tenantID, isoDate, staffID string) (hours, patients, services, staffIDs, staffNames []string, amounts []float64, currency string, err error) {
	for _, v := range demoVisits {
		if staffID != "" && v.staffID != staffID {
			continue
		}
		hours, patients, services = append(hours, v.hour), append(patients, v.patient), append(services, v.service)
		staffIDs, staffNames, amounts = append(staffIDs, v.staffID), append(staffNames, v.staff), append(amounts, v.amount)
	}
	return hours, patients, services, staffIDs, staffNames, amounts, "CLP", nil
}

var _ businessreports.DailySettlementReader = DemoSources{}
