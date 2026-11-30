// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas del controlador ProveedorJuridicoController (/v1/proveedor_juridico).

const (
	rutaProveedorJuridico  = "/v1/proveedor_juridico"
	tablaProveedorJuridico = "proveedor_juridico"
)

// cuerpoPostProveedorJuridico retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente.
func cuerpoPostProveedorJuridico(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoProveedorJuridico(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	return cuerpo
}

func TestProveedorJuridicoPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id es obligatorio: es el Id de Proveedor (relación 1:1)
	sinId := cuerpoPostProveedorJuridico(t)
	delete(sinId, "Id")
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaProveedorJuridico+"/", helpers.JSON(t, sinId)), http.StatusBadRequest)
	idInexistente := cuerpoPostProveedorJuridico(t)
	idInexistente["Id"] = helpers.IdInexistente
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaProveedorJuridico+"/", helpers.JSON(t, idInexistente)), http.StatusBadRequest)

	cuerpo := cuerpoPostProveedorJuridico(t)
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	helpers.VerificarIgual(t, "Id igual al de Proveedor", float64(id), cuerpo["Id"])

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaProveedorJuridico, id)

	helpers.ProbarPostInvalido(t, rutaProveedorJuridico)
	t.Log("TestProveedorJuridicoPost Finalizado Correctamente (OK)")
}

func TestProveedorJuridicoGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedorJuridico(t)
	helpers.ProbarGetOne(t, rutaProveedorJuridico, creado.Id)

	helpers.ProbarGetOneInexistente(t, rutaProveedorJuridico)
	t.Log("TestProveedorJuridicoGetOne Finalizado Correctamente (OK)")
}

func TestProveedorJuridicoGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedorJuridico(t)
	helpers.ProbarGetAll(t, rutaProveedorJuridico, tablaProveedorJuridico, creado.Id)
	t.Log("TestProveedorJuridicoGetAll Finalizado Correctamente (OK)")
}

func TestProveedorJuridicoPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedorJuridico(t)
	helpers.ProbarPut(t, rutaProveedorJuridico, tablaProveedorJuridico, creado.Id, "ProcedenciaEmpresaId", 2, "procedencia_empresa_id")
	t.Log("TestProveedorJuridicoPut Finalizado Correctamente (OK)")
}

func TestProveedorJuridicoDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedorJuridico(t)
	helpers.ProbarDelete(t, rutaProveedorJuridico, tablaProveedorJuridico, creado.Id)
	t.Log("TestProveedorJuridicoDelete Finalizado Correctamente (OK)")
}

// El campo CiudadOrigenId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorJuridicoCiudadOrigenIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorJuridico(t)
	delete(cuerpo, "CiudadOrigenId")
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorJuridico, id); dato["CiudadOrigenId"] != nil {
		t.Error("Se esperaba CiudadOrigenId nulo al omitirlo y se obtuvo", dato["CiudadOrigenId"])
	}
	if valor := helpers.Fila(t, tablaProveedorJuridico, id)["ciudad_origen_id"]; valor != nil {
		t.Error("Se esperaba ciudad_origen_id NULL en la base de datos al omitir CiudadOrigenId y se obtuvo", valor)
	}
	t.Log("TestProveedorJuridicoCiudadOrigenIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorJuridicoCiudadOrigenIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorJuridico(t)
	cuerpo["CiudadOrigenId"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorJuridico, id); dato["CiudadOrigenId"] != nil {
		t.Error("Se esperaba CiudadOrigenId nulo al enviar null y se obtuvo", dato["CiudadOrigenId"])
	}
	if valor := helpers.Fila(t, tablaProveedorJuridico, id)["ciudad_origen_id"]; valor != nil {
		t.Error("Se esperaba ciudad_origen_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorJuridicoCiudadOrigenIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo PaisOrigenId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorJuridicoPaisOrigenIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorJuridico(t)
	delete(cuerpo, "PaisOrigenId")
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorJuridico, id); dato["PaisOrigenId"] != nil {
		t.Error("Se esperaba PaisOrigenId nulo al omitirlo y se obtuvo", dato["PaisOrigenId"])
	}
	if valor := helpers.Fila(t, tablaProveedorJuridico, id)["pais_origen_id"]; valor != nil {
		t.Error("Se esperaba pais_origen_id NULL en la base de datos al omitir PaisOrigenId y se obtuvo", valor)
	}
	t.Log("TestProveedorJuridicoPaisOrigenIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorJuridicoPaisOrigenIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorJuridico(t)
	cuerpo["PaisOrigenId"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorJuridico, id); dato["PaisOrigenId"] != nil {
		t.Error("Se esperaba PaisOrigenId nulo al enviar null y se obtuvo", dato["PaisOrigenId"])
	}
	if valor := helpers.Fila(t, tablaProveedorJuridico, id)["pais_origen_id"]; valor != nil {
		t.Error("Se esperaba pais_origen_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorJuridicoPaisOrigenIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo CodigoPostal es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorJuridicoCodigoPostalOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorJuridico(t)
	delete(cuerpo, "CodigoPostal")
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorJuridico, id); dato["CodigoPostal"] != nil {
		t.Error("Se esperaba CodigoPostal nulo al omitirlo y se obtuvo", dato["CodigoPostal"])
	}
	if valor := helpers.Fila(t, tablaProveedorJuridico, id)["codigo_postal"]; valor != nil {
		t.Error("Se esperaba codigo_postal NULL en la base de datos al omitir CodigoPostal y se obtuvo", valor)
	}
	t.Log("TestProveedorJuridicoCodigoPostalOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorJuridicoCodigoPostalOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorJuridico(t)
	cuerpo["CodigoPostal"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorJuridico, id); dato["CodigoPostal"] != nil {
		t.Error("Se esperaba CodigoPostal nulo al enviar null y se obtuvo", dato["CodigoPostal"])
	}
	if valor := helpers.Fila(t, tablaProveedorJuridico, id)["codigo_postal"]; valor != nil {
		t.Error("Se esperaba codigo_postal NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorJuridicoCodigoPostalOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorJuridicoUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorJuridico(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorJuridico, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaProveedorJuridico, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestProveedorJuridicoUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorJuridicoUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedorJuridico(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaProveedorJuridico, tablaProveedorJuridico, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedorJuridico, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaProveedorJuridico, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorJuridicoUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
