// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias de models.AddProveedorNatural para los campos escalares opcionales, sin base de datos.

// TestProveedorNaturalCargo verifica el valor de cargo en el INSERT para
// los tres casos del campo Cargo.
func TestProveedorNaturalCargo(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "cargo", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			Cargo:                             nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "cargo", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.Cargo)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "cargo", esperado)
	})
}

// TestProveedorNaturalCargoGet verifica la lectura de cargo: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalCargoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"cargo": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "Cargo", nil, helpers.Desreferenciar(v.Cargo))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"cargo": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "Cargo", esperado, helpers.Desreferenciar(v.Cargo))
	})
}

// TestProveedorNaturalCargoUpdate verifica el valor de cargo en el UPDATE
// para los tres casos del campo Cargo.
func TestProveedorNaturalCargoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "cargo", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			Cargo:                             nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "cargo", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.Cargo)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "cargo", esperado)
	})
}

// TestProveedorNaturalMedicinaPrepagada verifica el valor de medicina_prepagada en el INSERT para
// los tres casos del campo MedicinaPrepagada.
func TestProveedorNaturalMedicinaPrepagada(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medicina_prepagada", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			MedicinaPrepagada:                 nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medicina_prepagada", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.MedicinaPrepagada)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medicina_prepagada", esperado)
	})
}

// TestProveedorNaturalMedicinaPrepagadaGet verifica la lectura de medicina_prepagada: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalMedicinaPrepagadaGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"medicina_prepagada": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "MedicinaPrepagada", nil, helpers.Desreferenciar(v.MedicinaPrepagada))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"medicina_prepagada": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "MedicinaPrepagada", esperado, helpers.Desreferenciar(v.MedicinaPrepagada))
	})
}

// TestProveedorNaturalMedicinaPrepagadaUpdate verifica el valor de medicina_prepagada en el UPDATE
// para los tres casos del campo MedicinaPrepagada.
func TestProveedorNaturalMedicinaPrepagadaUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medicina_prepagada", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			MedicinaPrepagada:                 nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medicina_prepagada", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.MedicinaPrepagada)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medicina_prepagada", esperado)
	})
}

// TestProveedorNaturalValorUvtPrepagada verifica el valor de valor_uvt_prepagada en el INSERT para
// los tres casos del campo ValorUvtPrepagada.
func TestProveedorNaturalValorUvtPrepagada(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_uvt_prepagada", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ValorUvtPrepagada:                 nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_uvt_prepagada", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ValorUvtPrepagada)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_uvt_prepagada", esperado)
	})
}

// TestProveedorNaturalValorUvtPrepagadaGet verifica la lectura de valor_uvt_prepagada: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalValorUvtPrepagadaGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"valor_uvt_prepagada": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ValorUvtPrepagada", nil, helpers.Desreferenciar(v.ValorUvtPrepagada))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1.5))
		helpers.DefinirFila(map[string]interface{}{"valor_uvt_prepagada": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ValorUvtPrepagada", esperado, helpers.Desreferenciar(v.ValorUvtPrepagada))
	})
}

// TestProveedorNaturalValorUvtPrepagadaUpdate verifica el valor de valor_uvt_prepagada en el UPDATE
// para los tres casos del campo ValorUvtPrepagada.
func TestProveedorNaturalValorUvtPrepagadaUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_uvt_prepagada", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ValorUvtPrepagada:                 nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_uvt_prepagada", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ValorUvtPrepagada)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_uvt_prepagada", esperado)
	})
}

// TestProveedorNaturalInteresViviendaAfc verifica el valor de interes_vivienda_afc en el INSERT para
// los tres casos del campo InteresViviendaAfc.
func TestProveedorNaturalInteresViviendaAfc(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "interes_vivienda_afc", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			InteresViviendaAfc:                nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "interes_vivienda_afc", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.InteresViviendaAfc)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "interes_vivienda_afc", esperado)
	})
}

// TestProveedorNaturalInteresViviendaAfcGet verifica la lectura de interes_vivienda_afc: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalInteresViviendaAfcGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"interes_vivienda_afc": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "InteresViviendaAfc", nil, helpers.Desreferenciar(v.InteresViviendaAfc))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1.5))
		helpers.DefinirFila(map[string]interface{}{"interes_vivienda_afc": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "InteresViviendaAfc", esperado, helpers.Desreferenciar(v.InteresViviendaAfc))
	})
}

// TestProveedorNaturalInteresViviendaAfcUpdate verifica el valor de interes_vivienda_afc en el UPDATE
// para los tres casos del campo InteresViviendaAfc.
func TestProveedorNaturalInteresViviendaAfcUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "interes_vivienda_afc", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			InteresViviendaAfc:                nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "interes_vivienda_afc", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.InteresViviendaAfc)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "interes_vivienda_afc", esperado)
	})
}

// TestProveedorNaturalDependienteHijoMejorEdad verifica el valor de dependiente_hijo_mejor_edad en el INSERT para
// los tres casos del campo DependienteHijoMejorEdad.
func TestProveedorNaturalDependienteHijoMejorEdad(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mejor_edad", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependienteHijoMejorEdad:          nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mejor_edad", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependienteHijoMejorEdad)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mejor_edad", esperado)
	})
}

// TestProveedorNaturalDependienteHijoMejorEdadGet verifica la lectura de dependiente_hijo_mejor_edad: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalDependienteHijoMejorEdadGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"dependiente_hijo_mejor_edad": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependienteHijoMejorEdad", nil, helpers.Desreferenciar(v.DependienteHijoMejorEdad))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"dependiente_hijo_mejor_edad": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependienteHijoMejorEdad", esperado, helpers.Desreferenciar(v.DependienteHijoMejorEdad))
	})
}

// TestProveedorNaturalDependienteHijoMejorEdadUpdate verifica el valor de dependiente_hijo_mejor_edad en el UPDATE
// para los tres casos del campo DependienteHijoMejorEdad.
func TestProveedorNaturalDependienteHijoMejorEdadUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mejor_edad", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependienteHijoMejorEdad:          nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mejor_edad", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependienteHijoMejorEdad)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mejor_edad", esperado)
	})
}

// TestProveedorNaturalDependienteHijoMenos23Estudiando verifica el valor de dependiente_hijo_menos23_estudiando en el INSERT para
// los tres casos del campo DependienteHijoMenos23Estudiando.
func TestProveedorNaturalDependienteHijoMenos23Estudiando(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_menos23_estudiando", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependienteHijoMenos23Estudiando:  nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_menos23_estudiando", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependienteHijoMenos23Estudiando)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_menos23_estudiando", esperado)
	})
}

// TestProveedorNaturalDependienteHijoMenos23EstudiandoGet verifica la lectura de dependiente_hijo_menos23_estudiando: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalDependienteHijoMenos23EstudiandoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"dependiente_hijo_menos23_estudiando": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependienteHijoMenos23Estudiando", nil, helpers.Desreferenciar(v.DependienteHijoMenos23Estudiando))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"dependiente_hijo_menos23_estudiando": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependienteHijoMenos23Estudiando", esperado, helpers.Desreferenciar(v.DependienteHijoMenos23Estudiando))
	})
}

// TestProveedorNaturalDependienteHijoMenos23EstudiandoUpdate verifica el valor de dependiente_hijo_menos23_estudiando en el UPDATE
// para los tres casos del campo DependienteHijoMenos23Estudiando.
func TestProveedorNaturalDependienteHijoMenos23EstudiandoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_menos23_estudiando", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependienteHijoMenos23Estudiando:  nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_menos23_estudiando", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependienteHijoMenos23Estudiando)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_menos23_estudiando", esperado)
	})
}

// TestProveedorNaturalDependienteHijoMas23Discapacitado verifica el valor de dependiente_hijo_mas23_discapacitado en el INSERT para
// los tres casos del campo DependienteHijoMas23Discapacitado.
func TestProveedorNaturalDependienteHijoMas23Discapacitado(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                 1,
			Cargo:                            helpers.Ptr("Prueba"),
			MedicinaPrepagada:                helpers.Ptr(true),
			ValorUvtPrepagada:                helpers.Ptr(1.5),
			InteresViviendaAfc:               helpers.Ptr(1.5),
			DependienteHijoMejorEdad:         helpers.Ptr(true),
			DependienteHijoMenos23Estudiando: helpers.Ptr(true),
			DependienteConyuge:               helpers.Ptr(true),
			DependientePadreOHermano:         helpers.Ptr(true),
			Pensionado:                       helpers.Ptr(true),
			ValorAfc:                         helpers.Ptr(1.5),
			ResponsableIva:                   helpers.Ptr(true),
			ResideColombia:                   helpers.Ptr(true),
			PensionVoluntaria:                helpers.Ptr(true),
			ValorPensionVoluntaria:           helpers.Ptr(1.5),
			ExperienciaLaboral:               helpers.Ptr(1),
			ExperienciaProfesional:           helpers.Ptr(1),
			UsuarioCreacionId:                helpers.Ptr(1),
			UsuarioModificacionId:            1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mas23_discapacitado", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependienteHijoMas23Discapacitado: nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mas23_discapacitado", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependienteHijoMas23Discapacitado)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mas23_discapacitado", esperado)
	})
}

// TestProveedorNaturalDependienteHijoMas23DiscapacitadoGet verifica la lectura de dependiente_hijo_mas23_discapacitado: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalDependienteHijoMas23DiscapacitadoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"dependiente_hijo_mas23_discapacitado": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependienteHijoMas23Discapacitado", nil, helpers.Desreferenciar(v.DependienteHijoMas23Discapacitado))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"dependiente_hijo_mas23_discapacitado": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependienteHijoMas23Discapacitado", esperado, helpers.Desreferenciar(v.DependienteHijoMas23Discapacitado))
	})
}

// TestProveedorNaturalDependienteHijoMas23DiscapacitadoUpdate verifica el valor de dependiente_hijo_mas23_discapacitado en el UPDATE
// para los tres casos del campo DependienteHijoMas23Discapacitado.
func TestProveedorNaturalDependienteHijoMas23DiscapacitadoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                               1,
			PaisNacimientoId:                 1,
			Cargo:                            helpers.Ptr("Prueba"),
			MedicinaPrepagada:                helpers.Ptr(true),
			ValorUvtPrepagada:                helpers.Ptr(1.5),
			InteresViviendaAfc:               helpers.Ptr(1.5),
			DependienteHijoMejorEdad:         helpers.Ptr(true),
			DependienteHijoMenos23Estudiando: helpers.Ptr(true),
			DependienteConyuge:               helpers.Ptr(true),
			DependientePadreOHermano:         helpers.Ptr(true),
			Pensionado:                       helpers.Ptr(true),
			ValorAfc:                         helpers.Ptr(1.5),
			ResponsableIva:                   helpers.Ptr(true),
			ResideColombia:                   helpers.Ptr(true),
			PensionVoluntaria:                helpers.Ptr(true),
			ValorPensionVoluntaria:           helpers.Ptr(1.5),
			ExperienciaLaboral:               helpers.Ptr(1),
			ExperienciaProfesional:           helpers.Ptr(1),
			UsuarioCreacionId:                helpers.Ptr(1),
			UsuarioModificacionId:            1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mas23_discapacitado", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependienteHijoMas23Discapacitado: nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mas23_discapacitado", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependienteHijoMas23Discapacitado)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_hijo_mas23_discapacitado", esperado)
	})
}

// TestProveedorNaturalDependienteConyuge verifica el valor de dependiente_conyuge en el INSERT para
// los tres casos del campo DependienteConyuge.
func TestProveedorNaturalDependienteConyuge(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_conyuge", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependienteConyuge:                nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_conyuge", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependienteConyuge)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_conyuge", esperado)
	})
}

// TestProveedorNaturalDependienteConyugeGet verifica la lectura de dependiente_conyuge: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalDependienteConyugeGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"dependiente_conyuge": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependienteConyuge", nil, helpers.Desreferenciar(v.DependienteConyuge))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"dependiente_conyuge": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependienteConyuge", esperado, helpers.Desreferenciar(v.DependienteConyuge))
	})
}

// TestProveedorNaturalDependienteConyugeUpdate verifica el valor de dependiente_conyuge en el UPDATE
// para los tres casos del campo DependienteConyuge.
func TestProveedorNaturalDependienteConyugeUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_conyuge", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependienteConyuge:                nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_conyuge", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependienteConyuge)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_conyuge", esperado)
	})
}

// TestProveedorNaturalDependientePadreOHermano verifica el valor de dependiente_padre_o_hermano en el INSERT para
// los tres casos del campo DependientePadreOHermano.
func TestProveedorNaturalDependientePadreOHermano(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_padre_o_hermano", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependientePadreOHermano:          nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_padre_o_hermano", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependientePadreOHermano)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_padre_o_hermano", esperado)
	})
}

// TestProveedorNaturalDependientePadreOHermanoGet verifica la lectura de dependiente_padre_o_hermano: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalDependientePadreOHermanoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"dependiente_padre_o_hermano": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependientePadreOHermano", nil, helpers.Desreferenciar(v.DependientePadreOHermano))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"dependiente_padre_o_hermano": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "DependientePadreOHermano", esperado, helpers.Desreferenciar(v.DependientePadreOHermano))
	})
}

// TestProveedorNaturalDependientePadreOHermanoUpdate verifica el valor de dependiente_padre_o_hermano en el UPDATE
// para los tres casos del campo DependientePadreOHermano.
func TestProveedorNaturalDependientePadreOHermanoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_padre_o_hermano", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			DependientePadreOHermano:          nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_padre_o_hermano", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.DependientePadreOHermano)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependiente_padre_o_hermano", esperado)
	})
}

// TestProveedorNaturalPensionado verifica el valor de pensionado en el INSERT para
// los tres casos del campo Pensionado.
func TestProveedorNaturalPensionado(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pensionado", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			Pensionado:                        nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pensionado", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.Pensionado)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pensionado", esperado)
	})
}

// TestProveedorNaturalPensionadoGet verifica la lectura de pensionado: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalPensionadoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"pensionado": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "Pensionado", nil, helpers.Desreferenciar(v.Pensionado))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"pensionado": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "Pensionado", esperado, helpers.Desreferenciar(v.Pensionado))
	})
}

// TestProveedorNaturalPensionadoUpdate verifica el valor de pensionado en el UPDATE
// para los tres casos del campo Pensionado.
func TestProveedorNaturalPensionadoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pensionado", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			Pensionado:                        nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pensionado", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.Pensionado)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pensionado", esperado)
	})
}

// TestProveedorNaturalValorAfc verifica el valor de valor_afc en el INSERT para
// los tres casos del campo ValorAfc.
func TestProveedorNaturalValorAfc(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_afc", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ValorAfc:                          nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_afc", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ValorAfc)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_afc", esperado)
	})
}

// TestProveedorNaturalValorAfcGet verifica la lectura de valor_afc: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalValorAfcGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"valor_afc": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ValorAfc", nil, helpers.Desreferenciar(v.ValorAfc))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1.5))
		helpers.DefinirFila(map[string]interface{}{"valor_afc": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ValorAfc", esperado, helpers.Desreferenciar(v.ValorAfc))
	})
}

// TestProveedorNaturalValorAfcUpdate verifica el valor de valor_afc en el UPDATE
// para los tres casos del campo ValorAfc.
func TestProveedorNaturalValorAfcUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_afc", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ValorAfc:                          nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_afc", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ValorAfc)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_afc", esperado)
	})
}

// TestProveedorNaturalResponsableIva verifica el valor de responsable_iva en el INSERT para
// los tres casos del campo ResponsableIva.
func TestProveedorNaturalResponsableIva(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_iva", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ResponsableIva:                    nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_iva", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ResponsableIva)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_iva", esperado)
	})
}

// TestProveedorNaturalResponsableIvaGet verifica la lectura de responsable_iva: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalResponsableIvaGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"responsable_iva": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ResponsableIva", nil, helpers.Desreferenciar(v.ResponsableIva))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"responsable_iva": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ResponsableIva", esperado, helpers.Desreferenciar(v.ResponsableIva))
	})
}

// TestProveedorNaturalResponsableIvaUpdate verifica el valor de responsable_iva en el UPDATE
// para los tres casos del campo ResponsableIva.
func TestProveedorNaturalResponsableIvaUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_iva", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ResponsableIva:                    nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_iva", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ResponsableIva)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_iva", esperado)
	})
}

// TestProveedorNaturalResideColombia verifica el valor de reside_colombia en el INSERT para
// los tres casos del campo ResideColombia.
func TestProveedorNaturalResideColombia(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "reside_colombia", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ResideColombia:                    nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "reside_colombia", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ResideColombia)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "reside_colombia", esperado)
	})
}

// TestProveedorNaturalResideColombiaGet verifica la lectura de reside_colombia: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalResideColombiaGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"reside_colombia": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ResideColombia", nil, helpers.Desreferenciar(v.ResideColombia))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"reside_colombia": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ResideColombia", esperado, helpers.Desreferenciar(v.ResideColombia))
	})
}

// TestProveedorNaturalResideColombiaUpdate verifica el valor de reside_colombia en el UPDATE
// para los tres casos del campo ResideColombia.
func TestProveedorNaturalResideColombiaUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "reside_colombia", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ResideColombia:                    nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "reside_colombia", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ResideColombia)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "reside_colombia", esperado)
	})
}

// TestProveedorNaturalPensionVoluntaria verifica el valor de pension_voluntaria en el INSERT para
// los tres casos del campo PensionVoluntaria.
func TestProveedorNaturalPensionVoluntaria(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pension_voluntaria", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			PensionVoluntaria:                 nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pension_voluntaria", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.PensionVoluntaria)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pension_voluntaria", esperado)
	})
}

// TestProveedorNaturalPensionVoluntariaGet verifica la lectura de pension_voluntaria: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalPensionVoluntariaGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"pension_voluntaria": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "PensionVoluntaria", nil, helpers.Desreferenciar(v.PensionVoluntaria))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(true))
		helpers.DefinirFila(map[string]interface{}{"pension_voluntaria": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "PensionVoluntaria", esperado, helpers.Desreferenciar(v.PensionVoluntaria))
	})
}

// TestProveedorNaturalPensionVoluntariaUpdate verifica el valor de pension_voluntaria en el UPDATE
// para los tres casos del campo PensionVoluntaria.
func TestProveedorNaturalPensionVoluntariaUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pension_voluntaria", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			PensionVoluntaria:                 nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pension_voluntaria", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.PensionVoluntaria)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "pension_voluntaria", esperado)
	})
}

// TestProveedorNaturalValorPensionVoluntaria verifica el valor de valor_pension_voluntaria en el INSERT para
// los tres casos del campo ValorPensionVoluntaria.
func TestProveedorNaturalValorPensionVoluntaria(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_pension_voluntaria", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ValorPensionVoluntaria:            nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_pension_voluntaria", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ValorPensionVoluntaria)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_pension_voluntaria", esperado)
	})
}

// TestProveedorNaturalValorPensionVoluntariaGet verifica la lectura de valor_pension_voluntaria: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalValorPensionVoluntariaGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"valor_pension_voluntaria": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ValorPensionVoluntaria", nil, helpers.Desreferenciar(v.ValorPensionVoluntaria))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1.5))
		helpers.DefinirFila(map[string]interface{}{"valor_pension_voluntaria": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ValorPensionVoluntaria", esperado, helpers.Desreferenciar(v.ValorPensionVoluntaria))
	})
}

// TestProveedorNaturalValorPensionVoluntariaUpdate verifica el valor de valor_pension_voluntaria en el UPDATE
// para los tres casos del campo ValorPensionVoluntaria.
func TestProveedorNaturalValorPensionVoluntariaUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_pension_voluntaria", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ValorPensionVoluntaria:            nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_pension_voluntaria", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ValorPensionVoluntaria)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_pension_voluntaria", esperado)
	})
}

// TestProveedorNaturalExperienciaLaboral verifica el valor de experiencia_laboral en el INSERT para
// los tres casos del campo ExperienciaLaboral.
func TestProveedorNaturalExperienciaLaboral(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_laboral", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ExperienciaLaboral:                nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_laboral", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ExperienciaLaboral)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_laboral", esperado)
	})
}

// TestProveedorNaturalExperienciaLaboralGet verifica la lectura de experiencia_laboral: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalExperienciaLaboralGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"experiencia_laboral": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ExperienciaLaboral", nil, helpers.Desreferenciar(v.ExperienciaLaboral))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"experiencia_laboral": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ExperienciaLaboral", esperado, helpers.Desreferenciar(v.ExperienciaLaboral))
	})
}

// TestProveedorNaturalExperienciaLaboralUpdate verifica el valor de experiencia_laboral en el UPDATE
// para los tres casos del campo ExperienciaLaboral.
func TestProveedorNaturalExperienciaLaboralUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_laboral", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ExperienciaLaboral:                nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_laboral", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ExperienciaLaboral)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_laboral", esperado)
	})
}

// TestProveedorNaturalExperienciaProfesional verifica el valor de experiencia_profesional en el INSERT para
// los tres casos del campo ExperienciaProfesional.
func TestProveedorNaturalExperienciaProfesional(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_profesional", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ExperienciaProfesional:            nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_profesional", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ExperienciaProfesional)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_profesional", esperado)
	})
}

// TestProveedorNaturalExperienciaProfesionalGet verifica la lectura de experiencia_profesional: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalExperienciaProfesionalGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"experiencia_profesional": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ExperienciaProfesional", nil, helpers.Desreferenciar(v.ExperienciaProfesional))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"experiencia_profesional": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "ExperienciaProfesional", esperado, helpers.Desreferenciar(v.ExperienciaProfesional))
	})
}

// TestProveedorNaturalExperienciaProfesionalUpdate verifica el valor de experiencia_profesional en el UPDATE
// para los tres casos del campo ExperienciaProfesional.
func TestProveedorNaturalExperienciaProfesionalUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_profesional", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
			ExperienciaProfesional:            nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_profesional", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.ExperienciaProfesional)
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "experiencia_profesional", esperado)
	})
}

// TestProveedorNaturalUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestProveedorNaturalUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioModificacionId:             1,
			UsuarioCreacionId:                 nil,
		}
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.ProveedorNatural{
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddProveedorNatural(m); err != nil {
			t.Fatal("No se pudo agregar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestProveedorNaturalUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestProveedorNaturalUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetProveedorNaturalById(1)
		if err != nil {
			t.Fatal("No se pudo consultar ProveedorNatural:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestProveedorNaturalUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestProveedorNaturalUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioModificacionId:             1,
			UsuarioCreacionId:                 nil,
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioModificacionId:             1,
			UsuarioCreacionId:                 helpers.Ptr(7),
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.ProveedorNatural{
			Id:                                1,
			PaisNacimientoId:                  1,
			Cargo:                             helpers.Ptr("Prueba"),
			MedicinaPrepagada:                 helpers.Ptr(true),
			ValorUvtPrepagada:                 helpers.Ptr(1.5),
			InteresViviendaAfc:                helpers.Ptr(1.5),
			DependienteHijoMejorEdad:          helpers.Ptr(true),
			DependienteHijoMenos23Estudiando:  helpers.Ptr(true),
			DependienteHijoMas23Discapacitado: helpers.Ptr(true),
			DependienteConyuge:                helpers.Ptr(true),
			DependientePadreOHermano:          helpers.Ptr(true),
			Pensionado:                        helpers.Ptr(true),
			ValorAfc:                          helpers.Ptr(1.5),
			ResponsableIva:                    helpers.Ptr(true),
			ResideColombia:                    helpers.Ptr(true),
			PensionVoluntaria:                 helpers.Ptr(true),
			ValorPensionVoluntaria:            helpers.Ptr(1.5),
			ExperienciaLaboral:                helpers.Ptr(1),
			ExperienciaProfesional:            helpers.Ptr(1),
			UsuarioModificacionId:             1,
			UsuarioCreacionId:                 helpers.Ptr(9),
		}
		if err := models.UpdateProveedorNaturalById(m); err != nil {
			t.Fatal("No se pudo actualizar ProveedorNatural:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}
