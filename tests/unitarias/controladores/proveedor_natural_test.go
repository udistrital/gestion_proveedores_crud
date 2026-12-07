// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de ProveedorNaturalController (/v1/proveedor_natural), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaProveedorNatural = "/v1/proveedor_natural"

// ejemploProveedorNatural retorna la entidad con todos sus campos de ejemplo.
func ejemploProveedorNatural() *models.ProveedorNatural {
	return &models.ProveedorNatural{
		Id:                                1, // El esquema requiere enviar el Id explícitamente.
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
}

func cuerpoProveedorNatural(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploProveedorNatural())
}

// TestPostProveedorNaturalOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostProveedorNaturalOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoProveedorNatural(t)
	delete(cuerpo, "Cargo")
	delete(cuerpo, "MedicinaPrepagada")
	delete(cuerpo, "ValorUvtPrepagada")
	delete(cuerpo, "InteresViviendaAfc")
	delete(cuerpo, "DependienteHijoMejorEdad")
	delete(cuerpo, "DependienteHijoMenos23Estudiando")
	delete(cuerpo, "DependienteHijoMas23Discapacitado")
	delete(cuerpo, "DependienteConyuge")
	delete(cuerpo, "DependientePadreOHermano")
	delete(cuerpo, "Pensionado")
	delete(cuerpo, "ValorAfc")
	delete(cuerpo, "ResponsableIva")
	delete(cuerpo, "ResideColombia")
	delete(cuerpo, "PensionVoluntaria")
	delete(cuerpo, "ValorPensionVoluntaria")
	delete(cuerpo, "ExperienciaLaboral")
	delete(cuerpo, "ExperienciaProfesional")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaProveedorNatural, cuerpo, []helpers.CampoOpcional{
		{Campo: "Cargo", Columna: "cargo", Valor: nil},
		{Campo: "MedicinaPrepagada", Columna: "medicina_prepagada", Valor: nil},
		{Campo: "ValorUvtPrepagada", Columna: "valor_uvt_prepagada", Valor: nil},
		{Campo: "InteresViviendaAfc", Columna: "interes_vivienda_afc", Valor: nil},
		{Campo: "DependienteHijoMejorEdad", Columna: "dependiente_hijo_mejor_edad", Valor: nil},
		{Campo: "DependienteHijoMenos23Estudiando", Columna: "dependiente_hijo_menos23_estudiando", Valor: nil},
		{Campo: "DependienteHijoMas23Discapacitado", Columna: "dependiente_hijo_mas23_discapacitado", Valor: nil},
		{Campo: "DependienteConyuge", Columna: "dependiente_conyuge", Valor: nil},
		{Campo: "DependientePadreOHermano", Columna: "dependiente_padre_o_hermano", Valor: nil},
		{Campo: "Pensionado", Columna: "pensionado", Valor: nil},
		{Campo: "ValorAfc", Columna: "valor_afc", Valor: nil},
		{Campo: "ResponsableIva", Columna: "responsable_iva", Valor: nil},
		{Campo: "ResideColombia", Columna: "reside_colombia", Valor: nil},
		{Campo: "PensionVoluntaria", Columna: "pension_voluntaria", Valor: nil},
		{Campo: "ValorPensionVoluntaria", Columna: "valor_pension_voluntaria", Valor: nil},
		{Campo: "ExperienciaLaboral", Columna: "experiencia_laboral", Valor: nil},
		{Campo: "ExperienciaProfesional", Columna: "experiencia_profesional", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostProveedorNaturalOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostProveedorNaturalOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoProveedorNatural(t)
	cuerpo["Cargo"] = nil
	cuerpo["MedicinaPrepagada"] = nil
	cuerpo["ValorUvtPrepagada"] = nil
	cuerpo["InteresViviendaAfc"] = nil
	cuerpo["DependienteHijoMejorEdad"] = nil
	cuerpo["DependienteHijoMenos23Estudiando"] = nil
	cuerpo["DependienteHijoMas23Discapacitado"] = nil
	cuerpo["DependienteConyuge"] = nil
	cuerpo["DependientePadreOHermano"] = nil
	cuerpo["Pensionado"] = nil
	cuerpo["ValorAfc"] = nil
	cuerpo["ResponsableIva"] = nil
	cuerpo["ResideColombia"] = nil
	cuerpo["PensionVoluntaria"] = nil
	cuerpo["ValorPensionVoluntaria"] = nil
	cuerpo["ExperienciaLaboral"] = nil
	cuerpo["ExperienciaProfesional"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaProveedorNatural, cuerpo, []helpers.CampoOpcional{
		{Campo: "Cargo", Columna: "cargo", Valor: nil},
		{Campo: "MedicinaPrepagada", Columna: "medicina_prepagada", Valor: nil},
		{Campo: "ValorUvtPrepagada", Columna: "valor_uvt_prepagada", Valor: nil},
		{Campo: "InteresViviendaAfc", Columna: "interes_vivienda_afc", Valor: nil},
		{Campo: "DependienteHijoMejorEdad", Columna: "dependiente_hijo_mejor_edad", Valor: nil},
		{Campo: "DependienteHijoMenos23Estudiando", Columna: "dependiente_hijo_menos23_estudiando", Valor: nil},
		{Campo: "DependienteHijoMas23Discapacitado", Columna: "dependiente_hijo_mas23_discapacitado", Valor: nil},
		{Campo: "DependienteConyuge", Columna: "dependiente_conyuge", Valor: nil},
		{Campo: "DependientePadreOHermano", Columna: "dependiente_padre_o_hermano", Valor: nil},
		{Campo: "Pensionado", Columna: "pensionado", Valor: nil},
		{Campo: "ValorAfc", Columna: "valor_afc", Valor: nil},
		{Campo: "ResponsableIva", Columna: "responsable_iva", Valor: nil},
		{Campo: "ResideColombia", Columna: "reside_colombia", Valor: nil},
		{Campo: "PensionVoluntaria", Columna: "pension_voluntaria", Valor: nil},
		{Campo: "ValorPensionVoluntaria", Columna: "valor_pension_voluntaria", Valor: nil},
		{Campo: "ExperienciaLaboral", Columna: "experiencia_laboral", Valor: nil},
		{Campo: "ExperienciaProfesional", Columna: "experiencia_profesional", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostProveedorNaturalOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostProveedorNaturalOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedorNatural()
	helpers.ProbarPostOpcionales(t, rutaProveedorNatural, cuerpoProveedorNatural(t), []helpers.CampoOpcional{
		{Campo: "Cargo", Columna: "cargo", Valor: helpers.Desreferenciar(ejemplo.Cargo)},
		{Campo: "MedicinaPrepagada", Columna: "medicina_prepagada", Valor: helpers.Desreferenciar(ejemplo.MedicinaPrepagada)},
		{Campo: "ValorUvtPrepagada", Columna: "valor_uvt_prepagada", Valor: helpers.Desreferenciar(ejemplo.ValorUvtPrepagada)},
		{Campo: "InteresViviendaAfc", Columna: "interes_vivienda_afc", Valor: helpers.Desreferenciar(ejemplo.InteresViviendaAfc)},
		{Campo: "DependienteHijoMejorEdad", Columna: "dependiente_hijo_mejor_edad", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMejorEdad)},
		{Campo: "DependienteHijoMenos23Estudiando", Columna: "dependiente_hijo_menos23_estudiando", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMenos23Estudiando)},
		{Campo: "DependienteHijoMas23Discapacitado", Columna: "dependiente_hijo_mas23_discapacitado", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMas23Discapacitado)},
		{Campo: "DependienteConyuge", Columna: "dependiente_conyuge", Valor: helpers.Desreferenciar(ejemplo.DependienteConyuge)},
		{Campo: "DependientePadreOHermano", Columna: "dependiente_padre_o_hermano", Valor: helpers.Desreferenciar(ejemplo.DependientePadreOHermano)},
		{Campo: "Pensionado", Columna: "pensionado", Valor: helpers.Desreferenciar(ejemplo.Pensionado)},
		{Campo: "ValorAfc", Columna: "valor_afc", Valor: helpers.Desreferenciar(ejemplo.ValorAfc)},
		{Campo: "ResponsableIva", Columna: "responsable_iva", Valor: helpers.Desreferenciar(ejemplo.ResponsableIva)},
		{Campo: "ResideColombia", Columna: "reside_colombia", Valor: helpers.Desreferenciar(ejemplo.ResideColombia)},
		{Campo: "PensionVoluntaria", Columna: "pension_voluntaria", Valor: helpers.Desreferenciar(ejemplo.PensionVoluntaria)},
		{Campo: "ValorPensionVoluntaria", Columna: "valor_pension_voluntaria", Valor: helpers.Desreferenciar(ejemplo.ValorPensionVoluntaria)},
		{Campo: "ExperienciaLaboral", Columna: "experiencia_laboral", Valor: helpers.Desreferenciar(ejemplo.ExperienciaLaboral)},
		{Campo: "ExperienciaProfesional", Columna: "experiencia_profesional", Valor: helpers.Desreferenciar(ejemplo.ExperienciaProfesional)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetProveedorNaturalOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetProveedorNaturalOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaProveedorNatural, []helpers.CampoOpcional{
		{Campo: "Cargo", Columna: "cargo", Valor: nil},
		{Campo: "MedicinaPrepagada", Columna: "medicina_prepagada", Valor: nil},
		{Campo: "ValorUvtPrepagada", Columna: "valor_uvt_prepagada", Valor: nil},
		{Campo: "InteresViviendaAfc", Columna: "interes_vivienda_afc", Valor: nil},
		{Campo: "DependienteHijoMejorEdad", Columna: "dependiente_hijo_mejor_edad", Valor: nil},
		{Campo: "DependienteHijoMenos23Estudiando", Columna: "dependiente_hijo_menos23_estudiando", Valor: nil},
		{Campo: "DependienteHijoMas23Discapacitado", Columna: "dependiente_hijo_mas23_discapacitado", Valor: nil},
		{Campo: "DependienteConyuge", Columna: "dependiente_conyuge", Valor: nil},
		{Campo: "DependientePadreOHermano", Columna: "dependiente_padre_o_hermano", Valor: nil},
		{Campo: "Pensionado", Columna: "pensionado", Valor: nil},
		{Campo: "ValorAfc", Columna: "valor_afc", Valor: nil},
		{Campo: "ResponsableIva", Columna: "responsable_iva", Valor: nil},
		{Campo: "ResideColombia", Columna: "reside_colombia", Valor: nil},
		{Campo: "PensionVoluntaria", Columna: "pension_voluntaria", Valor: nil},
		{Campo: "ValorPensionVoluntaria", Columna: "valor_pension_voluntaria", Valor: nil},
		{Campo: "ExperienciaLaboral", Columna: "experiencia_laboral", Valor: nil},
		{Campo: "ExperienciaProfesional", Columna: "experiencia_profesional", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetProveedorNaturalOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetProveedorNaturalOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedorNatural()
	helpers.ProbarGetOpcionales(t, rutaProveedorNatural, []helpers.CampoOpcional{
		{Campo: "Cargo", Columna: "cargo", Valor: helpers.Desreferenciar(ejemplo.Cargo)},
		{Campo: "MedicinaPrepagada", Columna: "medicina_prepagada", Valor: helpers.Desreferenciar(ejemplo.MedicinaPrepagada)},
		{Campo: "ValorUvtPrepagada", Columna: "valor_uvt_prepagada", Valor: helpers.Desreferenciar(ejemplo.ValorUvtPrepagada)},
		{Campo: "InteresViviendaAfc", Columna: "interes_vivienda_afc", Valor: helpers.Desreferenciar(ejemplo.InteresViviendaAfc)},
		{Campo: "DependienteHijoMejorEdad", Columna: "dependiente_hijo_mejor_edad", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMejorEdad)},
		{Campo: "DependienteHijoMenos23Estudiando", Columna: "dependiente_hijo_menos23_estudiando", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMenos23Estudiando)},
		{Campo: "DependienteHijoMas23Discapacitado", Columna: "dependiente_hijo_mas23_discapacitado", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMas23Discapacitado)},
		{Campo: "DependienteConyuge", Columna: "dependiente_conyuge", Valor: helpers.Desreferenciar(ejemplo.DependienteConyuge)},
		{Campo: "DependientePadreOHermano", Columna: "dependiente_padre_o_hermano", Valor: helpers.Desreferenciar(ejemplo.DependientePadreOHermano)},
		{Campo: "Pensionado", Columna: "pensionado", Valor: helpers.Desreferenciar(ejemplo.Pensionado)},
		{Campo: "ValorAfc", Columna: "valor_afc", Valor: helpers.Desreferenciar(ejemplo.ValorAfc)},
		{Campo: "ResponsableIva", Columna: "responsable_iva", Valor: helpers.Desreferenciar(ejemplo.ResponsableIva)},
		{Campo: "ResideColombia", Columna: "reside_colombia", Valor: helpers.Desreferenciar(ejemplo.ResideColombia)},
		{Campo: "PensionVoluntaria", Columna: "pension_voluntaria", Valor: helpers.Desreferenciar(ejemplo.PensionVoluntaria)},
		{Campo: "ValorPensionVoluntaria", Columna: "valor_pension_voluntaria", Valor: helpers.Desreferenciar(ejemplo.ValorPensionVoluntaria)},
		{Campo: "ExperienciaLaboral", Columna: "experiencia_laboral", Valor: helpers.Desreferenciar(ejemplo.ExperienciaLaboral)},
		{Campo: "ExperienciaProfesional", Columna: "experiencia_profesional", Valor: helpers.Desreferenciar(ejemplo.ExperienciaProfesional)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutProveedorNaturalOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutProveedorNaturalOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoProveedorNatural(t)
	delete(cuerpo, "Cargo")
	delete(cuerpo, "MedicinaPrepagada")
	delete(cuerpo, "ValorUvtPrepagada")
	delete(cuerpo, "InteresViviendaAfc")
	delete(cuerpo, "DependienteHijoMejorEdad")
	delete(cuerpo, "DependienteHijoMenos23Estudiando")
	delete(cuerpo, "DependienteHijoMas23Discapacitado")
	delete(cuerpo, "DependienteConyuge")
	delete(cuerpo, "DependientePadreOHermano")
	delete(cuerpo, "Pensionado")
	delete(cuerpo, "ValorAfc")
	delete(cuerpo, "ResponsableIva")
	delete(cuerpo, "ResideColombia")
	delete(cuerpo, "PensionVoluntaria")
	delete(cuerpo, "ValorPensionVoluntaria")
	delete(cuerpo, "ExperienciaLaboral")
	delete(cuerpo, "ExperienciaProfesional")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaProveedorNatural, cuerpo, []helpers.CampoOpcional{
		{Campo: "Cargo", Columna: "cargo", Valor: nil, NoEnviada: false},
		{Campo: "MedicinaPrepagada", Columna: "medicina_prepagada", Valor: nil, NoEnviada: false},
		{Campo: "ValorUvtPrepagada", Columna: "valor_uvt_prepagada", Valor: nil, NoEnviada: false},
		{Campo: "InteresViviendaAfc", Columna: "interes_vivienda_afc", Valor: nil, NoEnviada: false},
		{Campo: "DependienteHijoMejorEdad", Columna: "dependiente_hijo_mejor_edad", Valor: nil, NoEnviada: false},
		{Campo: "DependienteHijoMenos23Estudiando", Columna: "dependiente_hijo_menos23_estudiando", Valor: nil, NoEnviada: false},
		{Campo: "DependienteHijoMas23Discapacitado", Columna: "dependiente_hijo_mas23_discapacitado", Valor: nil, NoEnviada: false},
		{Campo: "DependienteConyuge", Columna: "dependiente_conyuge", Valor: nil, NoEnviada: false},
		{Campo: "DependientePadreOHermano", Columna: "dependiente_padre_o_hermano", Valor: nil, NoEnviada: false},
		{Campo: "Pensionado", Columna: "pensionado", Valor: nil, NoEnviada: false},
		{Campo: "ValorAfc", Columna: "valor_afc", Valor: nil, NoEnviada: false},
		{Campo: "ResponsableIva", Columna: "responsable_iva", Valor: nil, NoEnviada: false},
		{Campo: "ResideColombia", Columna: "reside_colombia", Valor: nil, NoEnviada: false},
		{Campo: "PensionVoluntaria", Columna: "pension_voluntaria", Valor: nil, NoEnviada: false},
		{Campo: "ValorPensionVoluntaria", Columna: "valor_pension_voluntaria", Valor: nil, NoEnviada: false},
		{Campo: "ExperienciaLaboral", Columna: "experiencia_laboral", Valor: nil, NoEnviada: false},
		{Campo: "ExperienciaProfesional", Columna: "experiencia_profesional", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutProveedorNaturalOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutProveedorNaturalOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoProveedorNatural(t)
	cuerpo["Cargo"] = nil
	cuerpo["MedicinaPrepagada"] = nil
	cuerpo["ValorUvtPrepagada"] = nil
	cuerpo["InteresViviendaAfc"] = nil
	cuerpo["DependienteHijoMejorEdad"] = nil
	cuerpo["DependienteHijoMenos23Estudiando"] = nil
	cuerpo["DependienteHijoMas23Discapacitado"] = nil
	cuerpo["DependienteConyuge"] = nil
	cuerpo["DependientePadreOHermano"] = nil
	cuerpo["Pensionado"] = nil
	cuerpo["ValorAfc"] = nil
	cuerpo["ResponsableIva"] = nil
	cuerpo["ResideColombia"] = nil
	cuerpo["PensionVoluntaria"] = nil
	cuerpo["ValorPensionVoluntaria"] = nil
	cuerpo["ExperienciaLaboral"] = nil
	cuerpo["ExperienciaProfesional"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaProveedorNatural, cuerpo, []helpers.CampoOpcional{
		{Campo: "Cargo", Columna: "cargo", Valor: nil, NoEnviada: false},
		{Campo: "MedicinaPrepagada", Columna: "medicina_prepagada", Valor: nil, NoEnviada: false},
		{Campo: "ValorUvtPrepagada", Columna: "valor_uvt_prepagada", Valor: nil, NoEnviada: false},
		{Campo: "InteresViviendaAfc", Columna: "interes_vivienda_afc", Valor: nil, NoEnviada: false},
		{Campo: "DependienteHijoMejorEdad", Columna: "dependiente_hijo_mejor_edad", Valor: nil, NoEnviada: false},
		{Campo: "DependienteHijoMenos23Estudiando", Columna: "dependiente_hijo_menos23_estudiando", Valor: nil, NoEnviada: false},
		{Campo: "DependienteHijoMas23Discapacitado", Columna: "dependiente_hijo_mas23_discapacitado", Valor: nil, NoEnviada: false},
		{Campo: "DependienteConyuge", Columna: "dependiente_conyuge", Valor: nil, NoEnviada: false},
		{Campo: "DependientePadreOHermano", Columna: "dependiente_padre_o_hermano", Valor: nil, NoEnviada: false},
		{Campo: "Pensionado", Columna: "pensionado", Valor: nil, NoEnviada: false},
		{Campo: "ValorAfc", Columna: "valor_afc", Valor: nil, NoEnviada: false},
		{Campo: "ResponsableIva", Columna: "responsable_iva", Valor: nil, NoEnviada: false},
		{Campo: "ResideColombia", Columna: "reside_colombia", Valor: nil, NoEnviada: false},
		{Campo: "PensionVoluntaria", Columna: "pension_voluntaria", Valor: nil, NoEnviada: false},
		{Campo: "ValorPensionVoluntaria", Columna: "valor_pension_voluntaria", Valor: nil, NoEnviada: false},
		{Campo: "ExperienciaLaboral", Columna: "experiencia_laboral", Valor: nil, NoEnviada: false},
		{Campo: "ExperienciaProfesional", Columna: "experiencia_profesional", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutProveedorNaturalOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutProveedorNaturalOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedorNatural()
	helpers.ProbarPutOpcionales(t, rutaProveedorNatural, cuerpoProveedorNatural(t), []helpers.CampoOpcional{
		{Campo: "Cargo", Columna: "cargo", Valor: helpers.Desreferenciar(ejemplo.Cargo)},
		{Campo: "MedicinaPrepagada", Columna: "medicina_prepagada", Valor: helpers.Desreferenciar(ejemplo.MedicinaPrepagada)},
		{Campo: "ValorUvtPrepagada", Columna: "valor_uvt_prepagada", Valor: helpers.Desreferenciar(ejemplo.ValorUvtPrepagada)},
		{Campo: "InteresViviendaAfc", Columna: "interes_vivienda_afc", Valor: helpers.Desreferenciar(ejemplo.InteresViviendaAfc)},
		{Campo: "DependienteHijoMejorEdad", Columna: "dependiente_hijo_mejor_edad", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMejorEdad)},
		{Campo: "DependienteHijoMenos23Estudiando", Columna: "dependiente_hijo_menos23_estudiando", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMenos23Estudiando)},
		{Campo: "DependienteHijoMas23Discapacitado", Columna: "dependiente_hijo_mas23_discapacitado", Valor: helpers.Desreferenciar(ejemplo.DependienteHijoMas23Discapacitado)},
		{Campo: "DependienteConyuge", Columna: "dependiente_conyuge", Valor: helpers.Desreferenciar(ejemplo.DependienteConyuge)},
		{Campo: "DependientePadreOHermano", Columna: "dependiente_padre_o_hermano", Valor: helpers.Desreferenciar(ejemplo.DependientePadreOHermano)},
		{Campo: "Pensionado", Columna: "pensionado", Valor: helpers.Desreferenciar(ejemplo.Pensionado)},
		{Campo: "ValorAfc", Columna: "valor_afc", Valor: helpers.Desreferenciar(ejemplo.ValorAfc)},
		{Campo: "ResponsableIva", Columna: "responsable_iva", Valor: helpers.Desreferenciar(ejemplo.ResponsableIva)},
		{Campo: "ResideColombia", Columna: "reside_colombia", Valor: helpers.Desreferenciar(ejemplo.ResideColombia)},
		{Campo: "PensionVoluntaria", Columna: "pension_voluntaria", Valor: helpers.Desreferenciar(ejemplo.PensionVoluntaria)},
		{Campo: "ValorPensionVoluntaria", Columna: "valor_pension_voluntaria", Valor: helpers.Desreferenciar(ejemplo.ValorPensionVoluntaria)},
		{Campo: "ExperienciaLaboral", Columna: "experiencia_laboral", Valor: helpers.Desreferenciar(ejemplo.ExperienciaLaboral)},
		{Campo: "ExperienciaProfesional", Columna: "experiencia_profesional", Valor: helpers.Desreferenciar(ejemplo.ExperienciaProfesional)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
