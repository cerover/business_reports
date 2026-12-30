# business_reports
<img src="docs/img/badges.svg">

Informes y estadísticas claras de gestión para cualquier organización o rubro en el ecosistema `webtyp`: desde una clínica comunitaria sin fines de lucro hasta un centro de servicios comerciales.

![Propuesta de pantalla](docs/img/propuesta-informes.png)

## ¿Por qué existe?

Quien dirige una organización —especialmente cuando su vocación es social o clínica y no financiera— necesita saber cuántas personas ayudó este año frente a los anteriores, dónde se pierden cupos y dónde faltan manos, sin enfrentarse a siglas técnicas ni gráficos difíciles de leer.

| Sin este módulo | Con este módulo |
|---|---|
| Consultas SQL escritas a mano acopladas a las tablas internas de otros módulos y PDFs generados fuera del navegador. | Lecturas 100 % tipadas mediante interfaces estrechas (`interfaces.go`), desacopladas de la base de datos de cada módulo. |
| Paneles llenos de siglas («KPI», «funnel») y gráficos complejos (dispersión, tortas de 20 partes, pirámides de 100 filas). | Un listado ordenado por prioridad —igual a las pantallas estándar de la app— con veredicto en lenguaje cotidiano, 3 cifras clave, barras horizontales simples y qué acción tomar. |
| Un mismo listado rígido para cualquier empresa. | Informes configurables por rubro y propósito (con o sin fines de lucro), e impresión directa en PDF con el membrete oficial vía [`webtyp.com/document`](https://github.com/webtyp/document). |

## Antes de comenzar

- **Entorno local:** Go `1.27+`, `gotest`, `definitionc` y `langc` instalados desde `webtyp.com/devflow` y `webtyp.com/lang`.
- **En la aplicación consumidora:** registrar un motor para `document.PrintOnly` en `Browser.DocumentEngines` (por ejemplo `webtyp.com/printhtml.NewEngine()`) y configurar los datos institucionales en `webtyp.com/organization` para el membrete automático.

## Guía paso a paso

### Paso 1: Verificar el repositorio en local

Objetivo: comprobar que el módulo compila y pasa las validaciones del ecosistema en tu computador.

```bash
# Ejecutar en tu computador, dentro de la carpeta del módulo, para compilar y validar pruebas:
cd ~/Dev/Project/cerover/modules/business_reports
gotest
```

Resultado esperado: `gotest` termina en verde sin errores ni dependencias hacia otros módulos de dominio.

### Paso 2: Conectarlo a tu aplicación

Objetivo: que la pantalla «Informes» aparezca en el menú. Se declara el módulo en `config/app.go`, su pantalla (`reportsui.Screens`) en `config/browser.go` y su construcción en `config/backend/backend.go`:

```go
// La agenda responde todas las lecturas (cada una es opcional: sin ella, sus informes no aparecen).
return businessreports.New(d.DB, businessreports.Deps{
	IDs: d.IDs, TenantID: d.TenantID, Zone: d.Zone, Publisher: d.Events,
	Attendance: booking, Services: booking, Team: booking, Community: booking, DailySettlement: booking,
})
```

Resultado esperado: una lista de 6 informes; solo la ve quien tiene uso [`ManagesEverything` o `ReadsOnly`](definition.go). El servidor manda los rótulos como clave y la pantalla los traduce ([labels.go](labels.go)).

## Mapa de documentación

| Orden | Documento | Qué pregunta responde y cuándo leerlo |
|---|---|---|
| 1 | [AGENTS.md](AGENTS.md) | Qué reglas de arquitectura, idioma, privacidad y cero deuda aplican antes de tocar cualquier archivo. |
| 2 | [Propuesta visual](docs/ui-reference/propuesta-informes.html) | Cómo se distribuyen la lista priorizada de informes a la derecha y la lectura clara con PDF a la izquierda. |
