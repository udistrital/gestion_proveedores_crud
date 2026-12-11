// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias de models.AddContacto para los campos escalares opcionales, sin base de datos.

// TestContactoNombreContacto verifica el valor de nombre_contacto en el INSERT para
// los tres casos del campo NombreContacto.
func TestContactoNombreContacto(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Contacto{
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_contacto", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Contacto{
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			NombreContacto:        nil,
		}
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_contacto", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Contacto{
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.NombreContacto)
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_contacto", esperado)
	})
}

// TestContactoNombreContactoGet verifica la lectura de nombre_contacto: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestContactoNombreContactoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"nombre_contacto": nil})
		v, err := models.GetContactoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Contacto:", err)
		}
		helpers.VerificarValorLeido(t, "NombreContacto", nil, helpers.Desreferenciar(v.NombreContacto))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"nombre_contacto": esperado})
		v, err := models.GetContactoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Contacto:", err)
		}
		helpers.VerificarValorLeido(t, "NombreContacto", esperado, helpers.Desreferenciar(v.NombreContacto))
	})
}

// TestContactoNombreContactoUpdate verifica el valor de nombre_contacto en el UPDATE
// para los tres casos del campo NombreContacto.
func TestContactoNombreContactoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Contacto{
			Id:                    1,
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_contacto", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Contacto{
			Id:                    1,
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			NombreContacto:        nil,
		}
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_contacto", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Contacto{
			Id:                    1,
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.NombreContacto)
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre_contacto", esperado)
	})
}

// TestContactoExtension verifica el valor de extension en el INSERT para
// los tres casos del campo Extension.
func TestContactoExtension(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Contacto{
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "extension", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Contacto{
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			Extension:             nil,
		}
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "extension", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Contacto{
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.Extension)
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "extension", esperado)
	})
}

// TestContactoExtensionGet verifica la lectura de extension: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestContactoExtensionGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"extension": nil})
		v, err := models.GetContactoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Contacto:", err)
		}
		helpers.VerificarValorLeido(t, "Extension", nil, helpers.Desreferenciar(v.Extension))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"extension": esperado})
		v, err := models.GetContactoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Contacto:", err)
		}
		helpers.VerificarValorLeido(t, "Extension", esperado, helpers.Desreferenciar(v.Extension))
	})
}

// TestContactoExtensionUpdate verifica el valor de extension en el UPDATE
// para los tres casos del campo Extension.
func TestContactoExtensionUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Contacto{
			Id:                    1,
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "extension", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Contacto{
			Id:                    1,
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			Extension:             nil,
		}
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "extension", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Contacto{
			Id:                    1,
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.Extension)
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "extension", esperado)
	})
}

// TestContactoUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestContactoUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Contacto{
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Contacto{
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Contacto{
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddContacto(m); err != nil {
			t.Fatal("No se pudo agregar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestContactoUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestContactoUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetContactoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Contacto:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetContactoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Contacto:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestContactoUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestContactoUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Contacto{
			Id:                    1,
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Contacto{
			Id:                    1,
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Contacto{
			Id:                    1,
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.Contacto{
			Id:                    1,
			NombreContacto:        helpers.Ptr("Prueba"),
			ValorEspecifico:       "Prueba",
			ProveedorId:           &models.Proveedor{Id: 1},
			TipoCanalContactoId:   1,
			Proposito:             "Prueba",
			Extension:             helpers.Ptr("Prueba"),
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdateContactoById(m); err != nil {
			t.Fatal("No se pudo actualizar Contacto:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}
