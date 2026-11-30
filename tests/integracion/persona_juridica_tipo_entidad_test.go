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

// Pruebas del controlador PersonaJuridicaTipoEntidadController (/v1/persona_juridica_tipo_entidad).

const (
	rutaPersonaJuridicaTipoEntidad  = "/v1/persona_juridica_tipo_entidad"
	tablaPersonaJuridicaTipoEntidad = "persona_juridica_tipo_entidad"
)

// cuerpoPostPersonaJuridicaTipoEntidad retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostPersonaJuridicaTipoEntidad(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoPersonaJuridicaTipoEntidad(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestPersonaJuridicaTipoEntidadPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, cuerpoPostPersonaJuridicaTipoEntidad(t))
	id2 := helpers.CrearPorPost(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, cuerpoPostPersonaJuridicaTipoEntidad(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaPersonaJuridicaTipoEntidad, id)

	// La llave foránea PersonaJuridicaId es obligatoria
	sinPersonaJuridicaId := cuerpoPostPersonaJuridicaTipoEntidad(t)
	sinPersonaJuridicaId["PersonaJuridicaId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaPersonaJuridicaTipoEntidad+"/", helpers.JSON(t, sinPersonaJuridicaId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaPersonaJuridicaTipoEntidad)
	t.Log("TestPersonaJuridicaTipoEntidadPost Finalizado Correctamente (OK)")
}

func TestPersonaJuridicaTipoEntidadGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearPersonaJuridicaTipoEntidad(t)
	dato := helpers.ProbarGetOne(t, rutaPersonaJuridicaTipoEntidad, creado.Id)

	// La llave foránea PersonaJuridicaId viene expandida
	if relacionado, err := models.GetProveedorJuridicoById(creado.PersonaJuridicaId.Id); err != nil {
		t.Fatal("No se pudo consultar ProveedorJuridico:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "PersonaJuridicaId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaPersonaJuridicaTipoEntidad)
	t.Log("TestPersonaJuridicaTipoEntidadGetOne Finalizado Correctamente (OK)")
}

func TestPersonaJuridicaTipoEntidadGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearPersonaJuridicaTipoEntidad(t)
	dato := helpers.ProbarGetAll(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, creado.Id)

	// La llave foránea PersonaJuridicaId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetProveedorJuridicoById(creado.PersonaJuridicaId.Id); err != nil {
		t.Fatal("No se pudo consultar ProveedorJuridico:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "PersonaJuridicaId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaPersonaJuridicaTipoEntidad, fmt.Sprintf("query=PersonaJuridicaId.Id:%d", creado.PersonaJuridicaId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por PersonaJuridicaId.Id y se obtuvo", l)
	}
	t.Log("TestPersonaJuridicaTipoEntidadGetAll Finalizado Correctamente (OK)")
}

func TestPersonaJuridicaTipoEntidadPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearPersonaJuridicaTipoEntidad(t)
	helpers.ProbarPut(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, creado.Id, "TipoEntidadId", 2, "tipo_entidad_id")
	t.Log("TestPersonaJuridicaTipoEntidadPut Finalizado Correctamente (OK)")
}

func TestPersonaJuridicaTipoEntidadDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearPersonaJuridicaTipoEntidad(t)
	helpers.ProbarDelete(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, creado.Id)
	t.Log("TestPersonaJuridicaTipoEntidadDelete Finalizado Correctamente (OK)")
}

// La llave foránea PersonaJuridicaId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestPersonaJuridicaTipoEntidadPersonaJuridicaIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, cuerpoPostPersonaJuridicaTipoEntidad(t), "PersonaJuridicaId")
	creado := helpers.CrearPersonaJuridicaTipoEntidad(t)
	helpers.ProbarPutFKInexistente(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, creado.Id, "PersonaJuridicaId")
	t.Log("TestPersonaJuridicaTipoEntidadPersonaJuridicaIdInexistente Finalizado Correctamente (OK)")
}

// El campo NombrePerfilEntidad es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestPersonaJuridicaTipoEntidadNombrePerfilEntidadOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostPersonaJuridicaTipoEntidad(t)
	delete(cuerpo, "NombrePerfilEntidad")
	id := helpers.CrearPorPost(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaPersonaJuridicaTipoEntidad, id); dato["NombrePerfilEntidad"] != nil {
		t.Error("Se esperaba NombrePerfilEntidad nulo al omitirlo y se obtuvo", dato["NombrePerfilEntidad"])
	}
	if valor := helpers.Fila(t, tablaPersonaJuridicaTipoEntidad, id)["nombre_perfil_entidad"]; valor != nil {
		t.Error("Se esperaba nombre_perfil_entidad NULL en la base de datos al omitir NombrePerfilEntidad y se obtuvo", valor)
	}
	t.Log("TestPersonaJuridicaTipoEntidadNombrePerfilEntidadOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestPersonaJuridicaTipoEntidadNombrePerfilEntidadOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostPersonaJuridicaTipoEntidad(t)
	cuerpo["NombrePerfilEntidad"] = nil
	id := helpers.CrearPorPost(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaPersonaJuridicaTipoEntidad, id); dato["NombrePerfilEntidad"] != nil {
		t.Error("Se esperaba NombrePerfilEntidad nulo al enviar null y se obtuvo", dato["NombrePerfilEntidad"])
	}
	if valor := helpers.Fila(t, tablaPersonaJuridicaTipoEntidad, id)["nombre_perfil_entidad"]; valor != nil {
		t.Error("Se esperaba nombre_perfil_entidad NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestPersonaJuridicaTipoEntidadNombrePerfilEntidadOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestPersonaJuridicaTipoEntidadUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostPersonaJuridicaTipoEntidad(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaPersonaJuridicaTipoEntidad, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaPersonaJuridicaTipoEntidad, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestPersonaJuridicaTipoEntidadUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestPersonaJuridicaTipoEntidadUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostPersonaJuridicaTipoEntidad(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaPersonaJuridicaTipoEntidad, tablaPersonaJuridicaTipoEntidad, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaPersonaJuridicaTipoEntidad, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaPersonaJuridicaTipoEntidad, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestPersonaJuridicaTipoEntidadUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
