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
// ActividadEconomicaProveedorController (/v1/actividad_economica_proveedor), sin base de datos.

const rutaValidacionActividadEconomicaProveedor = "/v1/actividad_economica_proveedor"

// cuerpoValidacionActividadEconomicaProveedor retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionActividadEconomicaProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.ActividadEconomicaProveedor{
		ProveedorId:           &models.Proveedor{Id: 1},
		ActividadEconomicaId:  1,
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestActividadEconomicaProveedorGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionActividadEconomicaProveedor, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestActividadEconomicaProveedorPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionActividadEconomicaProveedor, helpers.JSON(t, cuerpoValidacionActividadEconomicaProveedor(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestActividadEconomicaProveedorDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionActividadEconomicaProveedor, "")
}

// La columna actividad_economica_id es NOT NULL: POST sin ActividadEconomicaId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestActividadEconomicaProveedorPostSinActividadEconomicaId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ActividadEconomicaId") },
		"null":    func(c map[string]interface{}) { c["ActividadEconomicaId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionActividadEconomicaProveedor(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionActividadEconomicaProveedor, cuerpo)
		})
	}
}

// La columna actividad_economica_id es NOT NULL: PUT sin ActividadEconomicaId, con null
// responde 400 sin actualizar.
func TestActividadEconomicaProveedorPutSinActividadEconomicaId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ActividadEconomicaId") },
		"null":    func(c map[string]interface{}) { c["ActividadEconomicaId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionActividadEconomicaProveedor(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionActividadEconomicaProveedor, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestActividadEconomicaProveedorPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionActividadEconomicaProveedor(t)
	cuerpo["ActividadEconomicaId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionActividadEconomicaProveedor+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
