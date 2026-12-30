package seed

import (
	businessreports "github.com/cerover/business_reports"
	"github.com/cerover/business_reports/migrate"
	"github.com/cerover/business_reports/ui"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/document"
	"webtyp.com/events/inprocess"
	"webtyp.com/orm"
	"webtyp.com/printhtml"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

const demoTenantID = "demo-community-center"

var demoLetterhead = document.Letterhead{
	Unit:   "Centro Comunitario (Demo)",
	Footer: "Av. Ejemplo 123 · Teléfono +56 2 0000 0000",
}

// Demo arma la demostración autónoma de business_reports sobre storage/mem y datos ficticios multi-año.
// El demonio webtyp la levanta directamente sin carpeta web/ en el repositorio.
//
// Ejemplo: demo, err := seed.Demo()
func Demo() (view.Demo, error) {
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	zone, err := time.LoadZone("America/Santiago")
	if err != nil {
		return view.Demo{}, err
	}
	db := orm.New(mem.New())
	src := DemoSources{}
	mod, err := businessreports.New(db, businessreports.Deps{
		IDs:             ids,
		TenantID:        demoTenantID,
		Zone:            zone,
		Publisher:       &inprocess.Broker{},
		Profile:         businessreports.ProfileCommunityClinic,
		Attendance:      src,
		Services:        src,
		Team:            src,
		Community:       src,
		DailySettlement: src,
	})
	if err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:      string(ui.Label),
		Timezone:   "America/Santiago",
		Cases:      []view.DemoCase{{Name: "Community center", ActingAs: "demo-director"}},
		Modules:    []crud.Module{mod},
		Migrations: []ddl.Step{{Name: businessreports.Definition.Name, Run: migrate.Migrate}},
		Screens: func(d view.BrowserDeps) []view.Screen {
			return ui.Screens(d)
		},
		DocumentEngines: []document.Engine{printhtml.NewEngine()},
		Letterhead:      demoLetterhead,
	}, nil
}
