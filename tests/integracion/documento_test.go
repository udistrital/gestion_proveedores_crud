// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas del controlador DocumentoController (/v1/documento).

const (
	rutaDocumento  = "/v1/documento"
	tablaDocumento = "documento"
)

// cuerpoPostDocumento retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostDocumento(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoDocumento(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestDocumentoPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpoPostDocumento(t))
	id2 := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpoPostDocumento(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaDocumento, id)

	// La llave foránea ProveedorId es obligatoria
	sinProveedorId := cuerpoPostDocumento(t)
	sinProveedorId["ProveedorId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaDocumento+"/", helpers.JSON(t, sinProveedorId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaDocumento)
	t.Log("TestDocumentoPost Finalizado Correctamente (OK)")
}

func TestDocumentoGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	dato := helpers.ProbarGetOne(t, rutaDocumento, creado.Id)

	// La llave foránea ProveedorId viene expandida
	if relacionado, err := models.GetProveedorById(creado.ProveedorId.Id); err != nil {
		t.Fatal("No se pudo consultar Proveedor:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "ProveedorId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaDocumento)
	t.Log("TestDocumentoGetOne Finalizado Correctamente (OK)")
}

func TestDocumentoGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	dato := helpers.ProbarGetAll(t, rutaDocumento, tablaDocumento, creado.Id)

	// La llave foránea ProveedorId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetProveedorById(creado.ProveedorId.Id); err != nil {
		t.Fatal("No se pudo consultar Proveedor:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "ProveedorId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaDocumento, fmt.Sprintf("query=ProveedorId.Id:%d", creado.ProveedorId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por ProveedorId.Id y se obtuvo", l)
	}
	t.Log("TestDocumentoGetAll Finalizado Correctamente (OK)")
}

func TestDocumentoPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	helpers.ProbarPut(t, rutaDocumento, tablaDocumento, creado.Id, "TipoDocumentoId", 2, "tipo_documento_id")
	t.Log("TestDocumentoPut Finalizado Correctamente (OK)")
}

func TestDocumentoDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	helpers.ProbarDelete(t, rutaDocumento, tablaDocumento, creado.Id)
	t.Log("TestDocumentoDelete Finalizado Correctamente (OK)")
}

// La llave foránea ProveedorId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestDocumentoProveedorIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaDocumento, tablaDocumento, cuerpoPostDocumento(t), "ProveedorId")
	creado := helpers.CrearDocumento(t)
	helpers.ProbarPutFKInexistente(t, rutaDocumento, tablaDocumento, creado.Id, "ProveedorId")
	t.Log("TestDocumentoProveedorIdInexistente Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDocumentoUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumento(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumento, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumento, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestDocumentoUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDocumentoUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumento(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumento, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumento, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDocumentoUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
