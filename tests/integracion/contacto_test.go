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

// Pruebas del controlador ContactoController (/v1/contacto).

const (
	rutaContacto  = "/v1/contacto"
	tablaContacto = "contacto"
)

// cuerpoPostContacto retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostContacto(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoContacto(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestContactoPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaContacto, tablaContacto, cuerpoPostContacto(t))
	id2 := helpers.CrearPorPost(t, rutaContacto, tablaContacto, cuerpoPostContacto(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaContacto, id)

	// La llave foránea ProveedorId es obligatoria
	sinProveedorId := cuerpoPostContacto(t)
	sinProveedorId["ProveedorId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaContacto+"/", helpers.JSON(t, sinProveedorId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaContacto)
	t.Log("TestContactoPost Finalizado Correctamente (OK)")
}

func TestContactoGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearContacto(t)
	dato := helpers.ProbarGetOne(t, rutaContacto, creado.Id)

	// La llave foránea ProveedorId viene expandida
	if relacionado, err := models.GetProveedorById(creado.ProveedorId.Id); err != nil {
		t.Fatal("No se pudo consultar Proveedor:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "ProveedorId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaContacto)
	t.Log("TestContactoGetOne Finalizado Correctamente (OK)")
}

func TestContactoGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearContacto(t)
	dato := helpers.ProbarGetAll(t, rutaContacto, tablaContacto, creado.Id)

	// La llave foránea ProveedorId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetProveedorById(creado.ProveedorId.Id); err != nil {
		t.Fatal("No se pudo consultar Proveedor:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "ProveedorId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaContacto, fmt.Sprintf("query=ProveedorId.Id:%d", creado.ProveedorId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por ProveedorId.Id y se obtuvo", l)
	}
	t.Log("TestContactoGetAll Finalizado Correctamente (OK)")
}

func TestContactoPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearContacto(t)
	helpers.ProbarPut(t, rutaContacto, tablaContacto, creado.Id, "ValorEspecifico", "Prueba-2", "valor_especifico")
	t.Log("TestContactoPut Finalizado Correctamente (OK)")
}

func TestContactoDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearContacto(t)
	helpers.ProbarDelete(t, rutaContacto, tablaContacto, creado.Id)
	t.Log("TestContactoDelete Finalizado Correctamente (OK)")
}

// La llave foránea ProveedorId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestContactoProveedorIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaContacto, tablaContacto, cuerpoPostContacto(t), "ProveedorId")
	creado := helpers.CrearContacto(t)
	helpers.ProbarPutFKInexistente(t, rutaContacto, tablaContacto, creado.Id, "ProveedorId")
	t.Log("TestContactoProveedorIdInexistente Finalizado Correctamente (OK)")
}

// El campo NombreContacto es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestContactoNombreContactoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostContacto(t)
	delete(cuerpo, "NombreContacto")
	id := helpers.CrearPorPost(t, rutaContacto, tablaContacto, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaContacto, id); dato["NombreContacto"] != nil {
		t.Error("Se esperaba NombreContacto nulo al omitirlo y se obtuvo", dato["NombreContacto"])
	}
	if valor := helpers.Fila(t, tablaContacto, id)["nombre_contacto"]; valor != nil {
		t.Error("Se esperaba nombre_contacto NULL en la base de datos al omitir NombreContacto y se obtuvo", valor)
	}
	t.Log("TestContactoNombreContactoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestContactoNombreContactoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostContacto(t)
	cuerpo["NombreContacto"] = nil
	id := helpers.CrearPorPost(t, rutaContacto, tablaContacto, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaContacto, id); dato["NombreContacto"] != nil {
		t.Error("Se esperaba NombreContacto nulo al enviar null y se obtuvo", dato["NombreContacto"])
	}
	if valor := helpers.Fila(t, tablaContacto, id)["nombre_contacto"]; valor != nil {
		t.Error("Se esperaba nombre_contacto NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestContactoNombreContactoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Extension es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestContactoExtensionOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostContacto(t)
	delete(cuerpo, "Extension")
	id := helpers.CrearPorPost(t, rutaContacto, tablaContacto, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaContacto, id); dato["Extension"] != nil {
		t.Error("Se esperaba Extension nulo al omitirlo y se obtuvo", dato["Extension"])
	}
	if valor := helpers.Fila(t, tablaContacto, id)["extension"]; valor != nil {
		t.Error("Se esperaba extension NULL en la base de datos al omitir Extension y se obtuvo", valor)
	}
	t.Log("TestContactoExtensionOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestContactoExtensionOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostContacto(t)
	cuerpo["Extension"] = nil
	id := helpers.CrearPorPost(t, rutaContacto, tablaContacto, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaContacto, id); dato["Extension"] != nil {
		t.Error("Se esperaba Extension nulo al enviar null y se obtuvo", dato["Extension"])
	}
	if valor := helpers.Fila(t, tablaContacto, id)["extension"]; valor != nil {
		t.Error("Se esperaba extension NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestContactoExtensionOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestContactoUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostContacto(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaContacto, tablaContacto, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaContacto, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaContacto, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestContactoUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestContactoUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostContacto(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaContacto, tablaContacto, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaContacto, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaContacto, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestContactoUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
