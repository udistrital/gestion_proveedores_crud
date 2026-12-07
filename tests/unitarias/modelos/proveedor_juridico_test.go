// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias de models.AddProveedorJuridico para los campos escalares opcionales, sin base de datos.

// TestProveedorJuridicoCiudadOrigenId verifica el valor de ciudad_origen_id en el INSERT para
// los tres casos del campo CiudadOrigenId.
func TestProveedorJuridicoCiudadOrigenId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ciudad_origen_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			CiudadOrigenId:        nil,
		}
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ciudad_origen_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.CiudadOrigenId)
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ciudad_origen_id", esperado)
	})
}

// TestProveedorJuridicoCiudadOrigenIdGet verifica la lectura de ciudad_origen_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorJuridicoCiudadOrigenIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"ciudad_origen_id": nil})
		v, err := models.GetProveedorJuridicoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorJuridico:", err)
		}
		helpers.VerificarValorLeido(t, "CiudadOrigenId", nil, helpers.Desreferenciar(v.CiudadOrigenId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"ciudad_origen_id": esperado})
		v, err := models.GetProveedorJuridicoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorJuridico:", err)
		}
		helpers.VerificarValorLeido(t, "CiudadOrigenId", esperado, helpers.Desreferenciar(v.CiudadOrigenId))
	})
}

// TestProveedorJuridicoCiudadOrigenIdUpdate verifica el valor de ciudad_origen_id en el UPDATE
// para los tres casos del campo CiudadOrigenId.
func TestProveedorJuridicoCiudadOrigenIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ciudad_origen_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			CiudadOrigenId:        nil,
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ciudad_origen_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.CiudadOrigenId)
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ciudad_origen_id", esperado)
	})
}

// TestProveedorJuridicoPaisOrigenId verifica el valor de pais_origen_id en el INSERT para
// los tres casos del campo PaisOrigenId.
func TestProveedorJuridicoPaisOrigenId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pais_origen_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			PaisOrigenId:          nil,
		}
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pais_origen_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.PaisOrigenId)
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pais_origen_id", esperado)
	})
}

// TestProveedorJuridicoPaisOrigenIdGet verifica la lectura de pais_origen_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorJuridicoPaisOrigenIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"pais_origen_id": nil})
		v, err := models.GetProveedorJuridicoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorJuridico:", err)
		}
		helpers.VerificarValorLeido(t, "PaisOrigenId", nil, helpers.Desreferenciar(v.PaisOrigenId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"pais_origen_id": esperado})
		v, err := models.GetProveedorJuridicoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorJuridico:", err)
		}
		helpers.VerificarValorLeido(t, "PaisOrigenId", esperado, helpers.Desreferenciar(v.PaisOrigenId))
	})
}

// TestProveedorJuridicoPaisOrigenIdUpdate verifica el valor de pais_origen_id en el UPDATE
// para los tres casos del campo PaisOrigenId.
func TestProveedorJuridicoPaisOrigenIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pais_origen_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			PaisOrigenId:          nil,
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pais_origen_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.PaisOrigenId)
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pais_origen_id", esperado)
	})
}

// TestProveedorJuridicoCodigoPostal verifica el valor de codigo_postal en el INSERT para
// los tres casos del campo CodigoPostal.
func TestProveedorJuridicoCodigoPostal(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "codigo_postal", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			CodigoPostal:          nil,
		}
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "codigo_postal", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.CodigoPostal)
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "codigo_postal", esperado)
	})
}

// TestProveedorJuridicoCodigoPostalGet verifica la lectura de codigo_postal: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorJuridicoCodigoPostalGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"codigo_postal": nil})
		v, err := models.GetProveedorJuridicoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorJuridico:", err)
		}
		helpers.VerificarValorLeido(t, "CodigoPostal", nil, helpers.Desreferenciar(v.CodigoPostal))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"codigo_postal": esperado})
		v, err := models.GetProveedorJuridicoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorJuridico:", err)
		}
		helpers.VerificarValorLeido(t, "CodigoPostal", esperado, helpers.Desreferenciar(v.CodigoPostal))
	})
}

// TestProveedorJuridicoCodigoPostalUpdate verifica el valor de codigo_postal en el UPDATE
// para los tres casos del campo CodigoPostal.
func TestProveedorJuridicoCodigoPostalUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "codigo_postal", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
			CodigoPostal:          nil,
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "codigo_postal", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.CodigoPostal)
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "codigo_postal", esperado)
	})
}

// TestProveedorJuridicoUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestProveedorJuridicoUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioModificacionId: 1,
		}
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorJuridico{
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: 1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddProveedorJuridico(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestProveedorJuridicoUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorJuridicoUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetProveedorJuridicoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorJuridico:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetProveedorJuridicoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorJuridico:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestProveedorJuridicoUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestProveedorJuridicoUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioModificacionId: 1,
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.ProveedorJuridico{
			Id:                    1,
			ProcedenciaEmpresaId:  1,
			CiudadOrigenId:        helpers.Ptr(1),
			PaisOrigenId:          helpers.Ptr(1),
			CodigoPostal:          helpers.Ptr("Prueba"),
			TipoConformacionId:    1,
			ExclusividadProducto:  true,
			RegimenContributivo:   1,
			Pyme:                  true,
			RegistroMercantil:     true,
			SujetoRetencion:       true,
			AgenteRetenedor:       true,
			ResponsableIca:        true,
			ResponsableIva:        true,
			UsuarioModificacionId: 1,
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdateProveedorJuridicoById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorJuridico:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}
