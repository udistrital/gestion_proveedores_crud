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
// PerfilProveedorController (/v1/perfil_proveedor), sin base de datos.

const rutaValidacionPerfilProveedor = "/v1/perfil_proveedor"

// cuerpoValidacionPerfilProveedor retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionPerfilProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.PerfilProveedor{
		PerfilId:              1,
		ProveedorId:           &models.Proveedor{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestPerfilProveedorGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionPerfilProveedor, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestPerfilProveedorPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionPerfilProveedor, helpers.JSON(t, cuerpoValidacionPerfilProveedor(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestPerfilProveedorDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionPerfilProveedor, "")
}

// La columna perfil_id es NOT NULL: POST sin PerfilId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestPerfilProveedorPostSinPerfilId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "PerfilId") },
		"null":    func(c map[string]interface{}) { c["PerfilId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionPerfilProveedor(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionPerfilProveedor, cuerpo)
		})
	}
}

// La columna perfil_id es NOT NULL: PUT sin PerfilId, con null
// responde 400 sin actualizar.
func TestPerfilProveedorPutSinPerfilId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "PerfilId") },
		"null":    func(c map[string]interface{}) { c["PerfilId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionPerfilProveedor(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionPerfilProveedor, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestPerfilProveedorPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionPerfilProveedor(t)
	cuerpo["PerfilId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionPerfilProveedor+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
