package businessreports

import (
	"webtyp.com/document"
	"webtyp.com/fmt"
	"webtyp.com/lang"
)

// El servidor no conoce el idioma de quien mira: manda cada rótulo como clave entre estas marcas y la pantalla lo
// traduce. Los nombres de pacientes, servicios y profesionales viajan sin marca y nunca se traducen.
const (
	labelOpen  = "⟦"
	labelClose = "⟧"
)

func label(text lang.Text) string { return labelOpen + string(text) + labelClose }

// TranslateLabels cambia los rótulos marcados de un texto por su traducción al idioma de la pantalla.
//
// Ejemplo: titulo := businessreports.TranslateLabels(fila.Title)
func TranslateLabels(text string) string {
	out := ""
	for {
		start := fmt.Index(text, labelOpen)
		if start < 0 {
			return out + text
		}
		size := fmt.Index(text[start:], labelClose)
		if size < 0 {
			return out + text
		}
		key := text[start+len(labelOpen) : start+size]
		out += text[:start] + lang.Translate(lang.Text(key)).String()
		text = text[start+size+len(labelClose):]
	}
}

// TranslateDocument traduce los rótulos marcados de un informe antes de dibujarlo.
//
// Ejemplo: businessreports.TranslateDocument(&doc)
func TranslateDocument(doc *document.Doc) {
	for i := range doc.Blocks {
		b := &doc.Blocks[i]
		b.Text = TranslateLabels(b.Text)
		for r := range b.Rows {
			for c := range b.Rows[r].Cells {
				b.Rows[r].Cells[c].Text = TranslateLabels(b.Rows[r].Cells[c].Text)
			}
		}
		for c := range b.ChartItems {
			b.ChartItems[c].Label = TranslateLabels(b.ChartItems[c].Label)
			b.ChartItems[c].Detail = TranslateLabels(b.ChartItems[c].Detail)
		}
	}
}
