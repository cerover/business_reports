package ui

import (
	businessreports "github.com/cerover/business_reports"
	"webtyp.com/lang"
	"webtyp.com/svg"
)

// ID identifica la pantalla de informes en el menú de cualquier aplicación.
const ID = businessreports.ModelName

// Label es el título visible en el menú y en la cabecera (clave en inglés, traducida en lang.json).
const Label lang.Text = "Reports"

// IconReports es el identificador del ícono vectorial en el sprite de la app.
const IconReports svg.Icon = ID
