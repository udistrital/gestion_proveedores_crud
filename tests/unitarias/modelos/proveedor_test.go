// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias de models.AddProveedor para los campos escalares opcionales, sin base de datos.

// TestProveedorDescripcionPortafolio verifica el valor de descripcion_portafolio en el INSERT para
// los tres casos del campo DescripcionPortafolio.
func TestProveedorDescripcionPortafolio(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "descripcion_portafolio", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			DescripcionPortafolio: nil,
		}
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "descripcion_portafolio", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.DescripcionPortafolio)
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "descripcion_portafolio", esperado)
	})
}

// TestProveedorDescripcionPortafolioGet verifica la lectura de descripcion_portafolio: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorDescripcionPortafolioGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"descripcion_portafolio": nil})
		v, err := models.GetProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Proveedor:", err)
		}
		helpers.VerificarValorLeido(t, "DescripcionPortafolio", nil, helpers.Desreferenciar(v.DescripcionPortafolio))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"descripcion_portafolio": esperado})
		v, err := models.GetProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Proveedor:", err)
		}
		helpers.VerificarValorLeido(t, "DescripcionPortafolio", esperado, helpers.Desreferenciar(v.DescripcionPortafolio))
	})
}

// TestProveedorDescripcionPortafolioUpdate verifica el valor de descripcion_portafolio en el UPDATE
// para los tres casos del campo DescripcionPortafolio.
func TestProveedorDescripcionPortafolioUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "descripcion_portafolio", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			DescripcionPortafolio: nil,
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "descripcion_portafolio", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.DescripcionPortafolio)
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "descripcion_portafolio", esperado)
	})
}

// TestProveedorConsentimiento verifica el valor de consentimiento en el INSERT para
// los tres casos del campo Consentimiento.
func TestProveedorConsentimiento(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consentimiento", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			Consentimiento:        nil,
		}
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consentimiento", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.Consentimiento)
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consentimiento", esperado)
	})
}

// TestProveedorConsentimientoGet verifica la lectura de consentimiento: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorConsentimientoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"consentimiento": nil})
		v, err := models.GetProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Proveedor:", err)
		}
		helpers.VerificarValorLeido(t, "Consentimiento", nil, helpers.Desreferenciar(v.Consentimiento))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"consentimiento": esperado})
		v, err := models.GetProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Proveedor:", err)
		}
		helpers.VerificarValorLeido(t, "Consentimiento", esperado, helpers.Desreferenciar(v.Consentimiento))
	})
}

// TestProveedorConsentimientoUpdate verifica el valor de consentimiento en el UPDATE
// para los tres casos del campo Consentimiento.
func TestProveedorConsentimientoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consentimiento", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			Consentimiento:        nil,
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consentimiento", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.Consentimiento)
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consentimiento", esperado)
	})
}

// TestProveedorTerceroId verifica el valor de tercero_id en el INSERT para
// los tres casos del campo TerceroId.
func TestProveedorTerceroId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tercero_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			TerceroId:             nil,
		}
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tercero_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.TerceroId)
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tercero_id", esperado)
	})
}

// TestProveedorTerceroIdGet verifica la lectura de tercero_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorTerceroIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"tercero_id": nil})
		v, err := models.GetProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Proveedor:", err)
		}
		helpers.VerificarValorLeido(t, "TerceroId", nil, helpers.Desreferenciar(v.TerceroId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"tercero_id": esperado})
		v, err := models.GetProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Proveedor:", err)
		}
		helpers.VerificarValorLeido(t, "TerceroId", esperado, helpers.Desreferenciar(v.TerceroId))
	})
}

// TestProveedorTerceroIdUpdate verifica el valor de tercero_id en el UPDATE
// para los tres casos del campo TerceroId.
func TestProveedorTerceroIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tercero_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			TerceroId:             nil,
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tercero_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.TerceroId)
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tercero_id", esperado)
	})
}

// TestProveedorUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestProveedorUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Proveedor{
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddProveedor(m); err != nil {
			t.Fatal("No se pudo agregar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestProveedorUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Proveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Proveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestProveedorUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestProveedorUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.Proveedor{
			Id:                    1,
			TipoProveedor:         1,
			DescripcionPortafolio: helpers.Ptr("Prueba"),
			Consentimiento:        helpers.Ptr(true),
			TerceroId:             helpers.Ptr(1),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdateProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar Proveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}
