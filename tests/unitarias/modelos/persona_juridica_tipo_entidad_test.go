// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias de models.AddPersonaJuridicaTipoEntidad para los campos escalares opcionales, sin base de datos.

// TestPersonaJuridicaTipoEntidadNombrePerfilEntidad verifica el valor de nombre_perfil_entidad en el INSERT para
// los tres casos del campo NombrePerfilEntidad.
func TestPersonaJuridicaTipoEntidadNombrePerfilEntidad(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.PersonaJuridicaTipoEntidad{
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddPersonaJuridicaTipoEntidad(m); err != nil {
			t.Fatal("No se pudo agregar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_perfil_entidad", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.PersonaJuridicaTipoEntidad{
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			NombrePerfilEntidad:   nil,
		}
		if _, err := models.AddPersonaJuridicaTipoEntidad(m); err != nil {
			t.Fatal("No se pudo agregar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_perfil_entidad", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.PersonaJuridicaTipoEntidad{
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.NombrePerfilEntidad)
		if _, err := models.AddPersonaJuridicaTipoEntidad(m); err != nil {
			t.Fatal("No se pudo agregar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_perfil_entidad", esperado)
	})
}

// TestPersonaJuridicaTipoEntidadNombrePerfilEntidadGet verifica la lectura de nombre_perfil_entidad: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestPersonaJuridicaTipoEntidadNombrePerfilEntidadGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"nombre_perfil_entidad": nil})
		v, err := models.GetPersonaJuridicaTipoEntidadById(1)
		if err != nil {
			t.Fatal("No se pudo consultar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarValorLeido(t, "NombrePerfilEntidad", nil, helpers.Desreferenciar(v.NombrePerfilEntidad))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"nombre_perfil_entidad": esperado})
		v, err := models.GetPersonaJuridicaTipoEntidadById(1)
		if err != nil {
			t.Fatal("No se pudo consultar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarValorLeido(t, "NombrePerfilEntidad", esperado, helpers.Desreferenciar(v.NombrePerfilEntidad))
	})
}

// TestPersonaJuridicaTipoEntidadNombrePerfilEntidadUpdate verifica el valor de nombre_perfil_entidad en el UPDATE
// para los tres casos del campo NombrePerfilEntidad.
func TestPersonaJuridicaTipoEntidadNombrePerfilEntidadUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.PersonaJuridicaTipoEntidad{
			Id:                    1,
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdatePersonaJuridicaTipoEntidadById(m); err != nil {
			t.Fatal("No se pudo actualizar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_perfil_entidad", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.PersonaJuridicaTipoEntidad{
			Id:                    1,
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			NombrePerfilEntidad:   nil,
		}
		if err := models.UpdatePersonaJuridicaTipoEntidadById(m); err != nil {
			t.Fatal("No se pudo actualizar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_perfil_entidad", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.PersonaJuridicaTipoEntidad{
			Id:                    1,
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.NombrePerfilEntidad)
		if err := models.UpdatePersonaJuridicaTipoEntidadById(m); err != nil {
			t.Fatal("No se pudo actualizar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_perfil_entidad", esperado)
	})
}

// TestPersonaJuridicaTipoEntidadUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestPersonaJuridicaTipoEntidadUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.PersonaJuridicaTipoEntidad{
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddPersonaJuridicaTipoEntidad(m); err != nil {
			t.Fatal("No se pudo agregar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.PersonaJuridicaTipoEntidad{
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddPersonaJuridicaTipoEntidad(m); err != nil {
			t.Fatal("No se pudo agregar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.PersonaJuridicaTipoEntidad{
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddPersonaJuridicaTipoEntidad(m); err != nil {
			t.Fatal("No se pudo agregar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestPersonaJuridicaTipoEntidadUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestPersonaJuridicaTipoEntidadUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetPersonaJuridicaTipoEntidadById(1)
		if err != nil {
			t.Fatal("No se pudo consultar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetPersonaJuridicaTipoEntidadById(1)
		if err != nil {
			t.Fatal("No se pudo consultar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestPersonaJuridicaTipoEntidadUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestPersonaJuridicaTipoEntidadUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.PersonaJuridicaTipoEntidad{
			Id:                    1,
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioModificacionId: 1,
		}
		if err := models.UpdatePersonaJuridicaTipoEntidadById(m); err != nil {
			t.Fatal("No se pudo actualizar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.PersonaJuridicaTipoEntidad{
			Id:                    1,
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdatePersonaJuridicaTipoEntidadById(m); err != nil {
			t.Fatal("No se pudo actualizar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.PersonaJuridicaTipoEntidad{
			Id:                    1,
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdatePersonaJuridicaTipoEntidadById(m); err != nil {
			t.Fatal("No se pudo actualizar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.PersonaJuridicaTipoEntidad{
			Id:                    1,
			NombrePerfilEntidad:   helpers.Ptr("Prueba"),
			TipoEntidadId:         1,
			PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdatePersonaJuridicaTipoEntidadById(m); err != nil {
			t.Fatal("No se pudo actualizar PersonaJuridicaTipoEntidad:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}
