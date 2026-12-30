package buildassets

import (
	"github.com/cerover/business_reports/ui"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS estiliza los controles de la tarjeta lateral de «Informes» usando solo recetas de widgetstyle.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.ReportStage{}).
		Root(
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.Fill(),
		).
		Part(ui.PartControls,
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part(ui.PartDaily,
			widgetstyle.FixedGrid(2, widgetstyle.Space2),
		).
		Part(ui.PartDailyField,
			widgetstyle.Fill(),
		).
		Part(ui.PartModalBody,
			widgetstyle.Stack(widgetstyle.Space3),
		).
		Part(ui.PartModalInput,
			widgetstyle.InputBox(),
		).
		Part(ui.PartModalActions,
			widgetstyle.Row(widgetstyle.Space2),
		).
		Stylesheet()
}
