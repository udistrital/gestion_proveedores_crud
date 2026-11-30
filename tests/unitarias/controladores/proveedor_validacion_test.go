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
// ProveedorController (/v1/proveedor), sin base de datos.

const rutaValidacionProveedor = "/v1/proveedor"

// cuerpoValidacionProveedor retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.Proveedor{
		TipoProveedor:         1,
		DescripcionPortafolio: helpers.Ptr("Prueba"),
		Consentimiento:        helpers.Ptr(true),
		TerceroId:             helpers.Ptr(1),
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionProveedor, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionProveedor, helpers.JSON(t, cuerpoValidacionProveedor(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionProveedor, "")
}

// La columna tipo_proveedor es NOT NULL: POST sin TipoProveedor, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorPostSinTipoProveedor(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoProveedor") },
		"null":    func(c map[string]interface{}) { c["TipoProveedor"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedor(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedor, cuerpo)
		})
	}
}

// La columna tipo_proveedor es NOT NULL: PUT sin TipoProveedor, con null
// responde 400 sin actualizar.
func TestProveedorPutSinTipoProveedor(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoProveedor") },
		"null":    func(c map[string]interface{}) { c["TipoProveedor"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedor(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedor, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestProveedorPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionProveedor(t)
	cuerpo["TipoProveedor"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionProveedor+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
