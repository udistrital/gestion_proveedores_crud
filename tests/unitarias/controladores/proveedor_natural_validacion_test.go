// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas de la capa de controlador de la validación de entradas de
// ProveedorNaturalController (/v1/proveedor_natural), sin base de datos.

const rutaValidacionProveedorNatural = "/v1/proveedor_natural"

// cuerpoValidacionProveedorNatural retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionProveedorNatural(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.ProveedorNatural{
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
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorNaturalGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionProveedorNatural, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorNaturalPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionProveedorNatural, helpers.JSON(t, cuerpoValidacionProveedorNatural(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorNaturalDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionProveedorNatural, "")
}

// La columna pais_nacimiento_id es NOT NULL: POST sin PaisNacimientoId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorNaturalPostSinPaisNacimientoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "PaisNacimientoId") },
		"null":    func(c map[string]interface{}) { c["PaisNacimientoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorNatural(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorNatural, cuerpo)
		})
	}
}

// La columna pais_nacimiento_id es NOT NULL: PUT sin PaisNacimientoId, con null
// responde 400 sin actualizar.
func TestProveedorNaturalPutSinPaisNacimientoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "PaisNacimientoId") },
		"null":    func(c map[string]interface{}) { c["PaisNacimientoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorNatural(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorNatural, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestProveedorNaturalPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionProveedorNatural(t)
	cuerpo["PaisNacimientoId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionProveedorNatural+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
