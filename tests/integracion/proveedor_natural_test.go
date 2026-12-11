// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas del controlador ProveedorNaturalController (/v1/proveedor_natural).

const (
	rutaProveedorNatural  = "/v1/proveedor_natural"
	tablaProveedorNatural = "proveedor_natural"
)

// cuerpoPostProveedorNatural retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente.
func cuerpoPostProveedorNatural(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoProveedorNatural(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	return cuerpo
}

func TestProveedorNaturalPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id es obligatorio: es el Id de Proveedor (relación 1:1)
	sinId := cuerpoPostProveedorNatural(t)
	delete(sinId, "Id")
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaProveedorNatural+"/", helpers.JSON(t, sinId)), http.StatusBadRequest)
	idInexistente := cuerpoPostProveedorNatural(t)
	idInexistente["Id"] = helpers.IdInexistente
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaProveedorNatural+"/", helpers.JSON(t, idInexistente)), http.StatusBadRequest)

	cuerpo := cuerpoPostProveedorNatural(t)
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	helpers.VerificarIgual(t, "Id igual al de Proveedor", float64(id), cuerpo["Id"])

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaProveedorNatural, id)

	helpers.ProbarPostInvalido(t, rutaProveedorNatural)
	t.Log("TestProveedorNaturalPost Finalizado Correctamente (OK)")
}

func TestProveedorNaturalGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedorNatural(t)
	helpers.ProbarGetOne(t, rutaProveedorNatural, creado.Id)

	helpers.ProbarGetOneInexistente(t, rutaProveedorNatural)
	t.Log("TestProveedorNaturalGetOne Finalizado Correctamente (OK)")
}

func TestProveedorNaturalGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedorNatural(t)
	helpers.ProbarGetAll(t, rutaProveedorNatural, tablaProveedorNatural, creado.Id)
	t.Log("TestProveedorNaturalGetAll Finalizado Correctamente (OK)")
}

func TestProveedorNaturalPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedorNatural(t)
	helpers.ProbarPut(t, rutaProveedorNatural, tablaProveedorNatural, creado.Id, "PaisNacimientoId", 2, "pais_nacimiento_id")
	t.Log("TestProveedorNaturalPut Finalizado Correctamente (OK)")
}

func TestProveedorNaturalDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedorNatural(t)
	helpers.ProbarDelete(t, rutaProveedorNatural, tablaProveedorNatural, creado.Id)
	t.Log("TestProveedorNaturalDelete Finalizado Correctamente (OK)")
}

// El campo Cargo es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalCargoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "Cargo")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["Cargo"] != nil {
		t.Error("Se esperaba Cargo nulo al omitirlo y se obtuvo", dato["Cargo"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["cargo"]; valor != nil {
		t.Error("Se esperaba cargo NULL en la base de datos al omitir Cargo y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalCargoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalCargoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["Cargo"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["Cargo"] != nil {
		t.Error("Se esperaba Cargo nulo al enviar null y se obtuvo", dato["Cargo"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["cargo"]; valor != nil {
		t.Error("Se esperaba cargo NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalCargoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo MedicinaPrepagada es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalMedicinaPrepagadaOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "MedicinaPrepagada")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["MedicinaPrepagada"] != nil {
		t.Error("Se esperaba MedicinaPrepagada nulo al omitirlo y se obtuvo", dato["MedicinaPrepagada"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["medicina_prepagada"]; valor != nil {
		t.Error("Se esperaba medicina_prepagada NULL en la base de datos al omitir MedicinaPrepagada y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalMedicinaPrepagadaOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalMedicinaPrepagadaOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["MedicinaPrepagada"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["MedicinaPrepagada"] != nil {
		t.Error("Se esperaba MedicinaPrepagada nulo al enviar null y se obtuvo", dato["MedicinaPrepagada"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["medicina_prepagada"]; valor != nil {
		t.Error("Se esperaba medicina_prepagada NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalMedicinaPrepagadaOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo ValorUvtPrepagada es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalValorUvtPrepagadaOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "ValorUvtPrepagada")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ValorUvtPrepagada"] != nil {
		t.Error("Se esperaba ValorUvtPrepagada nulo al omitirlo y se obtuvo", dato["ValorUvtPrepagada"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["valor_uvt_prepagada"]; valor != nil {
		t.Error("Se esperaba valor_uvt_prepagada NULL en la base de datos al omitir ValorUvtPrepagada y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalValorUvtPrepagadaOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalValorUvtPrepagadaOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["ValorUvtPrepagada"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ValorUvtPrepagada"] != nil {
		t.Error("Se esperaba ValorUvtPrepagada nulo al enviar null y se obtuvo", dato["ValorUvtPrepagada"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["valor_uvt_prepagada"]; valor != nil {
		t.Error("Se esperaba valor_uvt_prepagada NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalValorUvtPrepagadaOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo InteresViviendaAfc es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalInteresViviendaAfcOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "InteresViviendaAfc")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["InteresViviendaAfc"] != nil {
		t.Error("Se esperaba InteresViviendaAfc nulo al omitirlo y se obtuvo", dato["InteresViviendaAfc"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["interes_vivienda_afc"]; valor != nil {
		t.Error("Se esperaba interes_vivienda_afc NULL en la base de datos al omitir InteresViviendaAfc y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalInteresViviendaAfcOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalInteresViviendaAfcOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["InteresViviendaAfc"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["InteresViviendaAfc"] != nil {
		t.Error("Se esperaba InteresViviendaAfc nulo al enviar null y se obtuvo", dato["InteresViviendaAfc"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["interes_vivienda_afc"]; valor != nil {
		t.Error("Se esperaba interes_vivienda_afc NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalInteresViviendaAfcOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo DependienteHijoMejorEdad es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalDependienteHijoMejorEdadOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "DependienteHijoMejorEdad")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependienteHijoMejorEdad"] != nil {
		t.Error("Se esperaba DependienteHijoMejorEdad nulo al omitirlo y se obtuvo", dato["DependienteHijoMejorEdad"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_hijo_mejor_edad"]; valor != nil {
		t.Error("Se esperaba dependiente_hijo_mejor_edad NULL en la base de datos al omitir DependienteHijoMejorEdad y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependienteHijoMejorEdadOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalDependienteHijoMejorEdadOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["DependienteHijoMejorEdad"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependienteHijoMejorEdad"] != nil {
		t.Error("Se esperaba DependienteHijoMejorEdad nulo al enviar null y se obtuvo", dato["DependienteHijoMejorEdad"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_hijo_mejor_edad"]; valor != nil {
		t.Error("Se esperaba dependiente_hijo_mejor_edad NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependienteHijoMejorEdadOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo DependienteHijoMenos23Estudiando es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalDependienteHijoMenos23EstudiandoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "DependienteHijoMenos23Estudiando")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependienteHijoMenos23Estudiando"] != nil {
		t.Error("Se esperaba DependienteHijoMenos23Estudiando nulo al omitirlo y se obtuvo", dato["DependienteHijoMenos23Estudiando"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_hijo_menos23_estudiando"]; valor != nil {
		t.Error("Se esperaba dependiente_hijo_menos23_estudiando NULL en la base de datos al omitir DependienteHijoMenos23Estudiando y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependienteHijoMenos23EstudiandoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalDependienteHijoMenos23EstudiandoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["DependienteHijoMenos23Estudiando"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependienteHijoMenos23Estudiando"] != nil {
		t.Error("Se esperaba DependienteHijoMenos23Estudiando nulo al enviar null y se obtuvo", dato["DependienteHijoMenos23Estudiando"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_hijo_menos23_estudiando"]; valor != nil {
		t.Error("Se esperaba dependiente_hijo_menos23_estudiando NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependienteHijoMenos23EstudiandoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo DependienteHijoMas23Discapacitado es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalDependienteHijoMas23DiscapacitadoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "DependienteHijoMas23Discapacitado")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependienteHijoMas23Discapacitado"] != nil {
		t.Error("Se esperaba DependienteHijoMas23Discapacitado nulo al omitirlo y se obtuvo", dato["DependienteHijoMas23Discapacitado"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_hijo_mas23_discapacitado"]; valor != nil {
		t.Error("Se esperaba dependiente_hijo_mas23_discapacitado NULL en la base de datos al omitir DependienteHijoMas23Discapacitado y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependienteHijoMas23DiscapacitadoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalDependienteHijoMas23DiscapacitadoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["DependienteHijoMas23Discapacitado"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependienteHijoMas23Discapacitado"] != nil {
		t.Error("Se esperaba DependienteHijoMas23Discapacitado nulo al enviar null y se obtuvo", dato["DependienteHijoMas23Discapacitado"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_hijo_mas23_discapacitado"]; valor != nil {
		t.Error("Se esperaba dependiente_hijo_mas23_discapacitado NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependienteHijoMas23DiscapacitadoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo DependienteConyuge es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalDependienteConyugeOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "DependienteConyuge")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependienteConyuge"] != nil {
		t.Error("Se esperaba DependienteConyuge nulo al omitirlo y se obtuvo", dato["DependienteConyuge"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_conyuge"]; valor != nil {
		t.Error("Se esperaba dependiente_conyuge NULL en la base de datos al omitir DependienteConyuge y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependienteConyugeOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalDependienteConyugeOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["DependienteConyuge"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependienteConyuge"] != nil {
		t.Error("Se esperaba DependienteConyuge nulo al enviar null y se obtuvo", dato["DependienteConyuge"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_conyuge"]; valor != nil {
		t.Error("Se esperaba dependiente_conyuge NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependienteConyugeOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo DependientePadreOHermano es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalDependientePadreOHermanoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "DependientePadreOHermano")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependientePadreOHermano"] != nil {
		t.Error("Se esperaba DependientePadreOHermano nulo al omitirlo y se obtuvo", dato["DependientePadreOHermano"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_padre_o_hermano"]; valor != nil {
		t.Error("Se esperaba dependiente_padre_o_hermano NULL en la base de datos al omitir DependientePadreOHermano y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependientePadreOHermanoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalDependientePadreOHermanoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["DependientePadreOHermano"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["DependientePadreOHermano"] != nil {
		t.Error("Se esperaba DependientePadreOHermano nulo al enviar null y se obtuvo", dato["DependientePadreOHermano"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["dependiente_padre_o_hermano"]; valor != nil {
		t.Error("Se esperaba dependiente_padre_o_hermano NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalDependientePadreOHermanoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Pensionado es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalPensionadoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "Pensionado")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["Pensionado"] != nil {
		t.Error("Se esperaba Pensionado nulo al omitirlo y se obtuvo", dato["Pensionado"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["pensionado"]; valor != nil {
		t.Error("Se esperaba pensionado NULL en la base de datos al omitir Pensionado y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalPensionadoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalPensionadoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["Pensionado"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["Pensionado"] != nil {
		t.Error("Se esperaba Pensionado nulo al enviar null y se obtuvo", dato["Pensionado"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["pensionado"]; valor != nil {
		t.Error("Se esperaba pensionado NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalPensionadoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo ValorAfc es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalValorAfcOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "ValorAfc")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ValorAfc"] != nil {
		t.Error("Se esperaba ValorAfc nulo al omitirlo y se obtuvo", dato["ValorAfc"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["valor_afc"]; valor != nil {
		t.Error("Se esperaba valor_afc NULL en la base de datos al omitir ValorAfc y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalValorAfcOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalValorAfcOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["ValorAfc"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ValorAfc"] != nil {
		t.Error("Se esperaba ValorAfc nulo al enviar null y se obtuvo", dato["ValorAfc"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["valor_afc"]; valor != nil {
		t.Error("Se esperaba valor_afc NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalValorAfcOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo ResponsableIva es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalResponsableIvaOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "ResponsableIva")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ResponsableIva"] != nil {
		t.Error("Se esperaba ResponsableIva nulo al omitirlo y se obtuvo", dato["ResponsableIva"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["responsable_iva"]; valor != nil {
		t.Error("Se esperaba responsable_iva NULL en la base de datos al omitir ResponsableIva y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalResponsableIvaOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalResponsableIvaOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["ResponsableIva"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ResponsableIva"] != nil {
		t.Error("Se esperaba ResponsableIva nulo al enviar null y se obtuvo", dato["ResponsableIva"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["responsable_iva"]; valor != nil {
		t.Error("Se esperaba responsable_iva NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalResponsableIvaOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo ResideColombia es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalResideColombiaOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "ResideColombia")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ResideColombia"] != nil {
		t.Error("Se esperaba ResideColombia nulo al omitirlo y se obtuvo", dato["ResideColombia"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["reside_colombia"]; valor != nil {
		t.Error("Se esperaba reside_colombia NULL en la base de datos al omitir ResideColombia y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalResideColombiaOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalResideColombiaOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["ResideColombia"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ResideColombia"] != nil {
		t.Error("Se esperaba ResideColombia nulo al enviar null y se obtuvo", dato["ResideColombia"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["reside_colombia"]; valor != nil {
		t.Error("Se esperaba reside_colombia NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalResideColombiaOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo PensionVoluntaria es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalPensionVoluntariaOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "PensionVoluntaria")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["PensionVoluntaria"] != nil {
		t.Error("Se esperaba PensionVoluntaria nulo al omitirlo y se obtuvo", dato["PensionVoluntaria"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["pension_voluntaria"]; valor != nil {
		t.Error("Se esperaba pension_voluntaria NULL en la base de datos al omitir PensionVoluntaria y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalPensionVoluntariaOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalPensionVoluntariaOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["PensionVoluntaria"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["PensionVoluntaria"] != nil {
		t.Error("Se esperaba PensionVoluntaria nulo al enviar null y se obtuvo", dato["PensionVoluntaria"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["pension_voluntaria"]; valor != nil {
		t.Error("Se esperaba pension_voluntaria NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalPensionVoluntariaOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo ValorPensionVoluntaria es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalValorPensionVoluntariaOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "ValorPensionVoluntaria")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ValorPensionVoluntaria"] != nil {
		t.Error("Se esperaba ValorPensionVoluntaria nulo al omitirlo y se obtuvo", dato["ValorPensionVoluntaria"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["valor_pension_voluntaria"]; valor != nil {
		t.Error("Se esperaba valor_pension_voluntaria NULL en la base de datos al omitir ValorPensionVoluntaria y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalValorPensionVoluntariaOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalValorPensionVoluntariaOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["ValorPensionVoluntaria"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ValorPensionVoluntaria"] != nil {
		t.Error("Se esperaba ValorPensionVoluntaria nulo al enviar null y se obtuvo", dato["ValorPensionVoluntaria"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["valor_pension_voluntaria"]; valor != nil {
		t.Error("Se esperaba valor_pension_voluntaria NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalValorPensionVoluntariaOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo ExperienciaLaboral es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalExperienciaLaboralOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "ExperienciaLaboral")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ExperienciaLaboral"] != nil {
		t.Error("Se esperaba ExperienciaLaboral nulo al omitirlo y se obtuvo", dato["ExperienciaLaboral"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["experiencia_laboral"]; valor != nil {
		t.Error("Se esperaba experiencia_laboral NULL en la base de datos al omitir ExperienciaLaboral y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalExperienciaLaboralOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalExperienciaLaboralOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["ExperienciaLaboral"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ExperienciaLaboral"] != nil {
		t.Error("Se esperaba ExperienciaLaboral nulo al enviar null y se obtuvo", dato["ExperienciaLaboral"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["experiencia_laboral"]; valor != nil {
		t.Error("Se esperaba experiencia_laboral NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalExperienciaLaboralOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo ExperienciaProfesional es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalExperienciaProfesionalOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "ExperienciaProfesional")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ExperienciaProfesional"] != nil {
		t.Error("Se esperaba ExperienciaProfesional nulo al omitirlo y se obtuvo", dato["ExperienciaProfesional"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["experiencia_profesional"]; valor != nil {
		t.Error("Se esperaba experiencia_profesional NULL en la base de datos al omitir ExperienciaProfesional y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalExperienciaProfesionalOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalExperienciaProfesionalOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["ExperienciaProfesional"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["ExperienciaProfesional"] != nil {
		t.Error("Se esperaba ExperienciaProfesional nulo al enviar null y se obtuvo", dato["ExperienciaProfesional"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["experiencia_profesional"]; valor != nil {
		t.Error("Se esperaba experiencia_profesional NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalExperienciaProfesionalOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorNaturalUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorNaturalUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorNatural(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorNatural, tablaProveedorNatural, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorNatural, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaProveedorNatural, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorNaturalUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
