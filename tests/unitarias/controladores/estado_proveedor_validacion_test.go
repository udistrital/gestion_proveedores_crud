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
// EstadoProveedorController (/v1/estado_proveedor), sin base de datos.

const rutaValidacionEstadoProveedor = "/v1/estado_proveedor"

// cuerpoValidacionEstadoProveedor retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionEstadoProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.EstadoProveedor{
		EstadoId:              helpers.Ptr(1),
		ProveedorId:           &models.Proveedor{Id: 1},
		Observacion:           helpers.Ptr("Prueba"),
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestEstadoProveedorGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionEstadoProveedor, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestEstadoProveedorPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionEstadoProveedor, helpers.JSON(t, cuerpoValidacionEstadoProveedor(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestEstadoProveedorDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionEstadoProveedor, "")
}
