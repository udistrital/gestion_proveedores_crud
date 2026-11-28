// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias de models.AddCuentaBancaria para los campos escalares opcionales, sin base de datos.

// TestCuentaBancariaMontoCapitalAutorizado verifica el valor de monto_capital_autorizado en el INSERT para
// los tres casos del campo MontoCapitalAutorizado.
func TestCuentaBancariaMontoCapitalAutorizado(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.CuentaBancaria{
			TipoCuentaId:          1,
			NumeroCuenta:          "Prueba",
			EntidadBancariaId:     1,
			ContactoId:            &models.Contacto{Id: 1},
			ProveedorId:           &models.Proveedor{Id: 1},
			UsuarioCreacionId:     1,
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddCuentaBancaria(m); err != nil {
			t.Fatal("No se pudo agregar CuentaBancaria:", err)
		}
		helpers.VerificarColumnaEnviada(t, "monto_capital_autorizado", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.CuentaBancaria{
			TipoCuentaId:           1,
			NumeroCuenta:           "Prueba",
			EntidadBancariaId:      1,
			ContactoId:             &models.Contacto{Id: 1},
			ProveedorId:            &models.Proveedor{Id: 1},
			UsuarioCreacionId:      1,
			UsuarioModificacionId:  1,
			MontoCapitalAutorizado: nil,
		}
		if _, err := models.AddCuentaBancaria(m); err != nil {
			t.Fatal("No se pudo agregar CuentaBancaria:", err)
		}
		helpers.VerificarColumnaEnviada(t, "monto_capital_autorizado", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.CuentaBancaria{
			TipoCuentaId:           1,
			NumeroCuenta:           "Prueba",
			EntidadBancariaId:      1,
			ContactoId:             &models.Contacto{Id: 1},
			MontoCapitalAutorizado: helpers.Ptr(1.5),
			ProveedorId:            &models.Proveedor{Id: 1},
			UsuarioCreacionId:      1,
			UsuarioModificacionId:  1,
		}
		esperado := helpers.Desreferenciar(m.MontoCapitalAutorizado)
		if _, err := models.AddCuentaBancaria(m); err != nil {
			t.Fatal("No se pudo agregar CuentaBancaria:", err)
		}
		helpers.VerificarColumnaEnviada(t, "monto_capital_autorizado", esperado)
	})
}

// TestCuentaBancariaMontoCapitalAutorizadoGet verifica la lectura de monto_capital_autorizado: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestCuentaBancariaMontoCapitalAutorizadoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"monto_capital_autorizado": nil})
		v, err := models.GetCuentaBancariaById(1)
		if err != nil {
			t.Fatal("No se pudo consultar CuentaBancaria:", err)
		}
		helpers.VerificarValorLeido(t, "MontoCapitalAutorizado", nil, helpers.Desreferenciar(v.MontoCapitalAutorizado))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1.5))
		helpers.DefinirFila(map[string]interface{}{"monto_capital_autorizado": esperado})
		v, err := models.GetCuentaBancariaById(1)
		if err != nil {
			t.Fatal("No se pudo consultar CuentaBancaria:", err)
		}
		helpers.VerificarValorLeido(t, "MontoCapitalAutorizado", esperado, helpers.Desreferenciar(v.MontoCapitalAutorizado))
	})
}

// TestCuentaBancariaMontoCapitalAutorizadoUpdate verifica el valor de monto_capital_autorizado en el UPDATE
// para los tres casos del campo MontoCapitalAutorizado.
func TestCuentaBancariaMontoCapitalAutorizadoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.CuentaBancaria{
			Id:                    1,
			TipoCuentaId:          1,
			NumeroCuenta:          "Prueba",
			EntidadBancariaId:     1,
			ContactoId:            &models.Contacto{Id: 1},
			ProveedorId:           &models.Proveedor{Id: 1},
			UsuarioCreacionId:     1,
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateCuentaBancariaById(m); err != nil {
			t.Fatal("No se pudo actualizar CuentaBancaria:", err)
		}
		helpers.VerificarColumnaEnviada(t, "monto_capital_autorizado", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.CuentaBancaria{
			Id:                     1,
			TipoCuentaId:           1,
			NumeroCuenta:           "Prueba",
			EntidadBancariaId:      1,
			ContactoId:             &models.Contacto{Id: 1},
			ProveedorId:            &models.Proveedor{Id: 1},
			UsuarioCreacionId:      1,
			UsuarioModificacionId:  1,
			MontoCapitalAutorizado: nil,
		}
		if err := models.UpdateCuentaBancariaById(m); err != nil {
			t.Fatal("No se pudo actualizar CuentaBancaria:", err)
		}
		helpers.VerificarColumnaEnviada(t, "monto_capital_autorizado", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.CuentaBancaria{
			Id:                     1,
			TipoCuentaId:           1,
			NumeroCuenta:           "Prueba",
			EntidadBancariaId:      1,
			ContactoId:             &models.Contacto{Id: 1},
			MontoCapitalAutorizado: helpers.Ptr(1.5),
			ProveedorId:            &models.Proveedor{Id: 1},
			UsuarioCreacionId:      1,
			UsuarioModificacionId:  1,
		}
		esperado := helpers.Desreferenciar(m.MontoCapitalAutorizado)
		if err := models.UpdateCuentaBancariaById(m); err != nil {
			t.Fatal("No se pudo actualizar CuentaBancaria:", err)
		}
		helpers.VerificarColumnaEnviada(t, "monto_capital_autorizado", esperado)
	})
}
