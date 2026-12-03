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
// RepresentacionController (/v1/representacion), sin base de datos.

const rutaValidacionRepresentacion = "/v1/representacion"

// cuerpoValidacionRepresentacion retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionRepresentacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.Representacion{
		ProveedorId:           &models.Proveedor{Id: 1},
		RepresentanteId:       1,
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestRepresentacionGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionRepresentacion, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestRepresentacionPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionRepresentacion, helpers.JSON(t, cuerpoValidacionRepresentacion(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestRepresentacionDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionRepresentacion, "")
}

// La columna representante_id es NOT NULL: POST sin RepresentanteId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestRepresentacionPostSinRepresentanteId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "RepresentanteId") },
		"null":    func(c map[string]interface{}) { c["RepresentanteId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionRepresentacion(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionRepresentacion, cuerpo)
		})
	}
}

// La columna representante_id es NOT NULL: PUT sin RepresentanteId, con null
// responde 400 sin actualizar.
func TestRepresentacionPutSinRepresentanteId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "RepresentanteId") },
		"null":    func(c map[string]interface{}) { c["RepresentanteId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionRepresentacion(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionRepresentacion, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestRepresentacionPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionRepresentacion(t)
	cuerpo["RepresentanteId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionRepresentacion+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
