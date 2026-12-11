// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias de models.AddTituloProveedorNatural para los campos escalares opcionales, sin base de datos.

// TestTituloProveedorNaturalUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestTituloProveedorNaturalUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.TituloProveedorNatural{
			TituloObtenido:                  "Prueba",
			NucleoBasicoConocimientoSniesId: 1,
			ProveedorId:                     &models.Proveedor{Id: 1},
			PerfilId:                        1,
			UsuarioModificacionId:           1,
		}
		if _, err := models.AddTituloProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar TituloProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.TituloProveedorNatural{
			TituloObtenido:                  "Prueba",
			NucleoBasicoConocimientoSniesId: 1,
			ProveedorId:                     &models.Proveedor{Id: 1},
			PerfilId:                        1,
			UsuarioModificacionId:           1,
			UsuarioCreacionId:               nil,
		}
		if _, err := models.AddTituloProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar TituloProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.TituloProveedorNatural{
			TituloObtenido:                  "Prueba",
			NucleoBasicoConocimientoSniesId: 1,
			ProveedorId:                     &models.Proveedor{Id: 1},
			PerfilId:                        1,
			UsuarioCreacionId:               helpers.Ptr(1),
			UsuarioModificacionId:           1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddTituloProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar TituloProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestTituloProveedorNaturalUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestTituloProveedorNaturalUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetTituloProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar TituloProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetTituloProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar TituloProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestTituloProveedorNaturalUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestTituloProveedorNaturalUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.TituloProveedorNatural{
			Id:                              1,
			TituloObtenido:                  "Prueba",
			NucleoBasicoConocimientoSniesId: 1,
			ProveedorId:                     &models.Proveedor{Id: 1},
			PerfilId:                        1,
			UsuarioModificacionId:           1,
		}
		if err := models.UpdateTituloProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar TituloProveedorNatural:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.TituloProveedorNatural{
			Id:                              1,
			TituloObtenido:                  "Prueba",
			NucleoBasicoConocimientoSniesId: 1,
			ProveedorId:                     &models.Proveedor{Id: 1},
			PerfilId:                        1,
			UsuarioModificacionId:           1,
			UsuarioCreacionId:               nil,
		}
		if err := models.UpdateTituloProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar TituloProveedorNatural:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.TituloProveedorNatural{
			Id:                              1,
			TituloObtenido:                  "Prueba",
			NucleoBasicoConocimientoSniesId: 1,
			ProveedorId:                     &models.Proveedor{Id: 1},
			PerfilId:                        1,
			UsuarioModificacionId:           1,
			UsuarioCreacionId:               helpers.Ptr(7),
		}
		if err := models.UpdateTituloProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar TituloProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.TituloProveedorNatural{
			Id:                              1,
			TituloObtenido:                  "Prueba",
			NucleoBasicoConocimientoSniesId: 1,
			ProveedorId:                     &models.Proveedor{Id: 1},
			PerfilId:                        1,
			UsuarioModificacionId:           1,
			UsuarioCreacionId:               helpers.Ptr(9),
		}
		if err := models.UpdateTituloProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar TituloProveedorNatural:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}
