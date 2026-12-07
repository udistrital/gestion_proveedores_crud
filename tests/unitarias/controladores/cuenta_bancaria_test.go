// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de CuentaBancariaController (/v1/cuenta_bancaria), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaCuentaBancaria = "/v1/cuenta_bancaria"

// ejemploCuentaBancaria retorna la entidad con todos sus campos de ejemplo.
func ejemploCuentaBancaria() *models.CuentaBancaria {
	return &models.CuentaBancaria{
		TipoCuentaId:           1,
		NumeroCuenta:           "Prueba",
		EntidadBancariaId:      1,
		ContactoId:             &models.Contacto{Id: 1},
		MontoCapitalAutorizado: helpers.Ptr(1.5),
		ProveedorId:            &models.Proveedor{Id: 1},
		UsuarioCreacionId:      helpers.Ptr(1),
		UsuarioModificacionId:  1,
	}
}

func cuerpoCuentaBancaria(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploCuentaBancaria())
}

// TestPostCuentaBancariaOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostCuentaBancariaOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoCuentaBancaria(t)
	delete(cuerpo, "MontoCapitalAutorizado")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaCuentaBancaria, cuerpo, []helpers.CampoOpcional{
		{Campo: "MontoCapitalAutorizado", Columna: "monto_capital_autorizado", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostCuentaBancariaOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostCuentaBancariaOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoCuentaBancaria(t)
	cuerpo["MontoCapitalAutorizado"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaCuentaBancaria, cuerpo, []helpers.CampoOpcional{
		{Campo: "MontoCapitalAutorizado", Columna: "monto_capital_autorizado", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostCuentaBancariaOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostCuentaBancariaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploCuentaBancaria()
	helpers.ProbarPostOpcionales(t, rutaCuentaBancaria, cuerpoCuentaBancaria(t), []helpers.CampoOpcional{
		{Campo: "MontoCapitalAutorizado", Columna: "monto_capital_autorizado", Valor: helpers.Desreferenciar(ejemplo.MontoCapitalAutorizado)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetCuentaBancariaOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetCuentaBancariaOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaCuentaBancaria, []helpers.CampoOpcional{
		{Campo: "MontoCapitalAutorizado", Columna: "monto_capital_autorizado", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetCuentaBancariaOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetCuentaBancariaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploCuentaBancaria()
	helpers.ProbarGetOpcionales(t, rutaCuentaBancaria, []helpers.CampoOpcional{
		{Campo: "MontoCapitalAutorizado", Columna: "monto_capital_autorizado", Valor: helpers.Desreferenciar(ejemplo.MontoCapitalAutorizado)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutCuentaBancariaOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutCuentaBancariaOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoCuentaBancaria(t)
	delete(cuerpo, "MontoCapitalAutorizado")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaCuentaBancaria, cuerpo, []helpers.CampoOpcional{
		{Campo: "MontoCapitalAutorizado", Columna: "monto_capital_autorizado", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutCuentaBancariaOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutCuentaBancariaOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoCuentaBancaria(t)
	cuerpo["MontoCapitalAutorizado"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaCuentaBancaria, cuerpo, []helpers.CampoOpcional{
		{Campo: "MontoCapitalAutorizado", Columna: "monto_capital_autorizado", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutCuentaBancariaOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutCuentaBancariaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploCuentaBancaria()
	helpers.ProbarPutOpcionales(t, rutaCuentaBancaria, cuerpoCuentaBancaria(t), []helpers.CampoOpcional{
		{Campo: "MontoCapitalAutorizado", Columna: "monto_capital_autorizado", Valor: helpers.Desreferenciar(ejemplo.MontoCapitalAutorizado)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
