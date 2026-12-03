// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas de la capa de controlador de la validación de entradas de
// PersonaJuridicaTipoEntidadController (/v1/persona_juridica_tipo_entidad), sin base de datos.

const rutaValidacionPersonaJuridicaTipoEntidad = "/v1/persona_juridica_tipo_entidad"

// cuerpoValidacionPersonaJuridicaTipoEntidad retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionPersonaJuridicaTipoEntidad(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.PersonaJuridicaTipoEntidad{
		NombrePerfilEntidad:   helpers.Ptr("Prueba"),
		TipoEntidadId:         1,
		PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestPersonaJuridicaTipoEntidadGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionPersonaJuridicaTipoEntidad, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestPersonaJuridicaTipoEntidadPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionPersonaJuridicaTipoEntidad, helpers.JSON(t, cuerpoValidacionPersonaJuridicaTipoEntidad(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestPersonaJuridicaTipoEntidadDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionPersonaJuridicaTipoEntidad, "")
}

// La columna tipo_entidad_id es NOT NULL: POST sin TipoEntidadId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestPersonaJuridicaTipoEntidadPostSinTipoEntidadId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoEntidadId") },
		"null":    func(c map[string]interface{}) { c["TipoEntidadId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionPersonaJuridicaTipoEntidad(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionPersonaJuridicaTipoEntidad, cuerpo)
		})
	}
}

// La columna tipo_entidad_id es NOT NULL: PUT sin TipoEntidadId, con null
// responde 400 sin actualizar.
func TestPersonaJuridicaTipoEntidadPutSinTipoEntidadId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoEntidadId") },
		"null":    func(c map[string]interface{}) { c["TipoEntidadId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionPersonaJuridicaTipoEntidad(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionPersonaJuridicaTipoEntidad, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestPersonaJuridicaTipoEntidadPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionPersonaJuridicaTipoEntidad(t)
	cuerpo["TipoEntidadId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionPersonaJuridicaTipoEntidad+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
