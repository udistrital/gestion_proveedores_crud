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
// ContactoController (/v1/contacto), sin base de datos.

const rutaValidacionContacto = "/v1/contacto"

// cuerpoValidacionContacto retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionContacto(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.Contacto{
		NombreContacto:        helpers.Ptr("Prueba"),
		ValorEspecifico:       "Prueba",
		ProveedorId:           &models.Proveedor{Id: 1},
		TipoCanalContactoId:   1,
		Proposito:             "Prueba",
		Extension:             helpers.Ptr("Prueba"),
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestContactoGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionContacto, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestContactoPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionContacto, helpers.JSON(t, cuerpoValidacionContacto(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestContactoDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionContacto, "")
}

// La columna valor_especifico es NOT NULL: POST sin ValorEspecifico, con null o vacío
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestContactoPostSinValorEspecifico(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "ValorEspecifico") },
		"null":     func(c map[string]interface{}) { c["ValorEspecifico"] = nil },
		"vacio":    func(c map[string]interface{}) { c["ValorEspecifico"] = "" },
		"espacios": func(c map[string]interface{}) { c["ValorEspecifico"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionContacto(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionContacto, cuerpo)
		})
	}
}

// La columna valor_especifico es NOT NULL: PUT sin ValorEspecifico, con null o vacío
// responde 400 sin actualizar.
func TestContactoPutSinValorEspecifico(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "ValorEspecifico") },
		"null":     func(c map[string]interface{}) { c["ValorEspecifico"] = nil },
		"vacio":    func(c map[string]interface{}) { c["ValorEspecifico"] = "" },
		"espacios": func(c map[string]interface{}) { c["ValorEspecifico"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionContacto(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionContacto, cuerpo)
		})
	}
}

// La columna tipo_canal_contacto_id es NOT NULL: POST sin TipoCanalContactoId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestContactoPostSinTipoCanalContactoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoCanalContactoId") },
		"null":    func(c map[string]interface{}) { c["TipoCanalContactoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionContacto(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionContacto, cuerpo)
		})
	}
}

// La columna tipo_canal_contacto_id es NOT NULL: PUT sin TipoCanalContactoId, con null
// responde 400 sin actualizar.
func TestContactoPutSinTipoCanalContactoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoCanalContactoId") },
		"null":    func(c map[string]interface{}) { c["TipoCanalContactoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionContacto(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionContacto, cuerpo)
		})
	}
}

// La columna proposito es NOT NULL: POST sin Proposito, con null o vacío
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestContactoPostSinProposito(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "Proposito") },
		"null":     func(c map[string]interface{}) { c["Proposito"] = nil },
		"vacio":    func(c map[string]interface{}) { c["Proposito"] = "" },
		"espacios": func(c map[string]interface{}) { c["Proposito"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionContacto(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionContacto, cuerpo)
		})
	}
}

// La columna proposito es NOT NULL: PUT sin Proposito, con null o vacío
// responde 400 sin actualizar.
func TestContactoPutSinProposito(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "Proposito") },
		"null":     func(c map[string]interface{}) { c["Proposito"] = nil },
		"vacio":    func(c map[string]interface{}) { c["Proposito"] = "" },
		"espacios": func(c map[string]interface{}) { c["Proposito"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionContacto(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionContacto, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestContactoPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionContacto(t)
	cuerpo["TipoCanalContactoId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionContacto+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
