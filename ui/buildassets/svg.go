package buildassets

import (
	"github.com/cerover/business_reports/ui"
	"webtyp.com/svg/sprite"
)

// IconSvg entrega el ícono vectorial del módulo «Informes» (barras simples en currentColor).
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		sprite.Define(ui.IconReports, "0 0 24 24",
			sprite.Path("M4 20h16v-2H4v2zm2-4h3V9H6v7zm5 0h3V4h-3v12zm5 0h3v-5h-3v5z"),
		),
	)
}
