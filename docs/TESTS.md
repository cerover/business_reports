# Pruebas de `business_reports`

| Test | Rule |
|---|---|
| [TestReports_CatalogOmitsUnwiredSourcesAndOrdersByPriority](../tests/reports_test.go) | Solo muestra informes cuyas fuentes están inyectadas y respeta prioridad 1..N |
| [TestReports_ClosedPeriodCachesForeverAndOpenPeriodRefreshesNextDay](../tests/reports_test.go) | Períodos cerrados quedan guardados sin recalcular; períodos abiertos caducan al día siguiente; `force_refresh` recalcula y el documento incluye `BlockKindChart` |
| [TestReports_LoopbackSettingUpdateInvalidatesCacheAndHidesReport](../tests/reports_test.go) | Ocultar un informe vía `crud` lo quita del catálogo visible |
| [TestReports_DailySettlementByProfessional](../tests/reports_test.go) | La hoja del día de un profesional trae solo sus pacientes y su total; el resumen no nombra pacientes; una atención sin valor muestra «—»; ninguna hoja queda guardada |
| [TestReports_LabelsAreTranslatedOnScreenAndNamesAreNot](../tests/reports_test.go) | Los rótulos viajan como clave y se traducen en pantalla; los nombres de personas y servicios nunca se traducen |
