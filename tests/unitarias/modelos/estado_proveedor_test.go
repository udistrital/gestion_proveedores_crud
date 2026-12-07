// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias de models.AddEstadoProveedor para los campos escalares opcionales, sin base de datos.

// TestEstadoProveedorEstadoId verifica el valor de estado_id en el INSERT para
// los tres casos del campo EstadoId.
func TestEstadoProveedorEstadoId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.EstadoProveedor{
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "estado_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.EstadoProveedor{
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			EstadoId:              nil,
		}
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "estado_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.EstadoProveedor{
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.EstadoId)
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "estado_id", esperado)
	})
}

// TestEstadoProveedorEstadoIdGet verifica la lectura de estado_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestEstadoProveedorEstadoIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"estado_id": nil})
		v, err := models.GetEstadoProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar EstadoProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "EstadoId", nil, helpers.Desreferenciar(v.EstadoId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"estado_id": esperado})
		v, err := models.GetEstadoProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar EstadoProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "EstadoId", esperado, helpers.Desreferenciar(v.EstadoId))
	})
}

// TestEstadoProveedorEstadoIdUpdate verifica el valor de estado_id en el UPDATE
// para los tres casos del campo EstadoId.
func TestEstadoProveedorEstadoIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.EstadoProveedor{
			Id:                    1,
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "estado_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.EstadoProveedor{
			Id:                    1,
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			EstadoId:              nil,
		}
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "estado_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.EstadoProveedor{
			Id:                    1,
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.EstadoId)
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "estado_id", esperado)
	})
}

// TestEstadoProveedorObservacion verifica el valor de observacion en el INSERT para
// los tres casos del campo Observacion.
func TestEstadoProveedorObservacion(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.EstadoProveedor{
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observacion", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.EstadoProveedor{
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			Observacion:           nil,
		}
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observacion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.EstadoProveedor{
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.Observacion)
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observacion", esperado)
	})
}

// TestEstadoProveedorObservacionGet verifica la lectura de observacion: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestEstadoProveedorObservacionGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"observacion": nil})
		v, err := models.GetEstadoProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar EstadoProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "Observacion", nil, helpers.Desreferenciar(v.Observacion))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"observacion": esperado})
		v, err := models.GetEstadoProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar EstadoProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "Observacion", esperado, helpers.Desreferenciar(v.Observacion))
	})
}

// TestEstadoProveedorObservacionUpdate verifica el valor de observacion en el UPDATE
// para los tres casos del campo Observacion.
func TestEstadoProveedorObservacionUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.EstadoProveedor{
			Id:                    1,
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observacion", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.EstadoProveedor{
			Id:                    1,
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			Observacion:           nil,
		}
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observacion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.EstadoProveedor{
			Id:                    1,
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.Observacion)
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observacion", esperado)
	})
}

// TestEstadoProveedorUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestEstadoProveedorUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.EstadoProveedor{
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.EstadoProveedor{
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.EstadoProveedor{
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddEstadoProveedor(m); err != nil {
			t.Fatal("No se pudo agregar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestEstadoProveedorUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestEstadoProveedorUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetEstadoProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar EstadoProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetEstadoProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar EstadoProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestEstadoProveedorUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestEstadoProveedorUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.EstadoProveedor{
			Id:                    1,
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.EstadoProveedor{
			Id:                    1,
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.EstadoProveedor{
			Id:                    1,
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.EstadoProveedor{
			Id:                    1,
			EstadoId:              helpers.Ptr(1),
			ProveedorId:           &models.Proveedor{Id: 1},
			Observacion:           helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdateEstadoProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar EstadoProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}
