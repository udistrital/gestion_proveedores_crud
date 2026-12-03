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
// CuentaBancariaController (/v1/cuenta_bancaria), sin base de datos.

const rutaValidacionCuentaBancaria = "/v1/cuenta_bancaria"

// cuerpoValidacionCuentaBancaria retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionCuentaBancaria(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.CuentaBancaria{
		TipoCuentaId:           1,
		NumeroCuenta:           "Prueba",
		EntidadBancariaId:      1,
		ContactoId:             &models.Contacto{Id: 1},
		MontoCapitalAutorizado: helpers.Ptr(1.5),
		ProveedorId:            &models.Proveedor{Id: 1},
		UsuarioCreacionId:      helpers.Ptr(1),
		UsuarioModificacionId:  1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestCuentaBancariaGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionCuentaBancaria, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestCuentaBancariaPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionCuentaBancaria, helpers.JSON(t, cuerpoValidacionCuentaBancaria(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestCuentaBancariaDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionCuentaBancaria, "")
}

// La columna tipo_cuenta_id es NOT NULL: POST sin TipoCuentaId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestCuentaBancariaPostSinTipoCuentaId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoCuentaId") },
		"null":    func(c map[string]interface{}) { c["TipoCuentaId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionCuentaBancaria(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionCuentaBancaria, cuerpo)
		})
	}
}

// La columna tipo_cuenta_id es NOT NULL: PUT sin TipoCuentaId, con null
// responde 400 sin actualizar.
func TestCuentaBancariaPutSinTipoCuentaId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoCuentaId") },
		"null":    func(c map[string]interface{}) { c["TipoCuentaId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionCuentaBancaria(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionCuentaBancaria, cuerpo)
		})
	}
}

// La columna numero_cuenta es NOT NULL: POST sin NumeroCuenta, con null o vacío
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestCuentaBancariaPostSinNumeroCuenta(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "NumeroCuenta") },
		"null":     func(c map[string]interface{}) { c["NumeroCuenta"] = nil },
		"vacio":    func(c map[string]interface{}) { c["NumeroCuenta"] = "" },
		"espacios": func(c map[string]interface{}) { c["NumeroCuenta"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionCuentaBancaria(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionCuentaBancaria, cuerpo)
		})
	}
}

// La columna numero_cuenta es NOT NULL: PUT sin NumeroCuenta, con null o vacío
// responde 400 sin actualizar.
func TestCuentaBancariaPutSinNumeroCuenta(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "NumeroCuenta") },
		"null":     func(c map[string]interface{}) { c["NumeroCuenta"] = nil },
		"vacio":    func(c map[string]interface{}) { c["NumeroCuenta"] = "" },
		"espacios": func(c map[string]interface{}) { c["NumeroCuenta"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionCuentaBancaria(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionCuentaBancaria, cuerpo)
		})
	}
}

// La columna entidad_bancaria_id es NOT NULL: POST sin EntidadBancariaId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestCuentaBancariaPostSinEntidadBancariaId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "EntidadBancariaId") },
		"null":    func(c map[string]interface{}) { c["EntidadBancariaId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionCuentaBancaria(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionCuentaBancaria, cuerpo)
		})
	}
}

// La columna entidad_bancaria_id es NOT NULL: PUT sin EntidadBancariaId, con null
// responde 400 sin actualizar.
func TestCuentaBancariaPutSinEntidadBancariaId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "EntidadBancariaId") },
		"null":    func(c map[string]interface{}) { c["EntidadBancariaId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionCuentaBancaria(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionCuentaBancaria, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestCuentaBancariaPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionCuentaBancaria(t)
	cuerpo["TipoCuentaId"] = 0
	cuerpo["EntidadBancariaId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionCuentaBancaria+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
