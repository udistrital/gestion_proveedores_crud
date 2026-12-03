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
// TituloProveedorNaturalController (/v1/titulo_proveedor_natural), sin base de datos.

const rutaValidacionTituloProveedorNatural = "/v1/titulo_proveedor_natural"

// cuerpoValidacionTituloProveedorNatural retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionTituloProveedorNatural(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.TituloProveedorNatural{
		TituloObtenido:                  "Prueba",
		NucleoBasicoConocimientoSniesId: 1,
		ProveedorId:                     &models.Proveedor{Id: 1},
		PerfilId:                        1,
		UsuarioCreacionId:               helpers.Ptr(1),
		UsuarioModificacionId:           1,
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestTituloProveedorNaturalGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionTituloProveedorNatural, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestTituloProveedorNaturalPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionTituloProveedorNatural, helpers.JSON(t, cuerpoValidacionTituloProveedorNatural(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestTituloProveedorNaturalDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionTituloProveedorNatural, "")
}

// La columna titulo_obtenido es NOT NULL: POST sin TituloObtenido, con null o vacío
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestTituloProveedorNaturalPostSinTituloObtenido(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "TituloObtenido") },
		"null":     func(c map[string]interface{}) { c["TituloObtenido"] = nil },
		"vacio":    func(c map[string]interface{}) { c["TituloObtenido"] = "" },
		"espacios": func(c map[string]interface{}) { c["TituloObtenido"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionTituloProveedorNatural(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionTituloProveedorNatural, cuerpo)
		})
	}
}

// La columna titulo_obtenido es NOT NULL: PUT sin TituloObtenido, con null o vacío
// responde 400 sin actualizar.
func TestTituloProveedorNaturalPutSinTituloObtenido(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "TituloObtenido") },
		"null":     func(c map[string]interface{}) { c["TituloObtenido"] = nil },
		"vacio":    func(c map[string]interface{}) { c["TituloObtenido"] = "" },
		"espacios": func(c map[string]interface{}) { c["TituloObtenido"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionTituloProveedorNatural(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionTituloProveedorNatural, cuerpo)
		})
	}
}

// La columna nucleo_basico_conocimiento_snies_id es NOT NULL: POST sin NucleoBasicoConocimientoSniesId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestTituloProveedorNaturalPostSinNucleoBasicoConocimientoSniesId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "NucleoBasicoConocimientoSniesId") },
		"null":    func(c map[string]interface{}) { c["NucleoBasicoConocimientoSniesId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionTituloProveedorNatural(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionTituloProveedorNatural, cuerpo)
		})
	}
}

// La columna nucleo_basico_conocimiento_snies_id es NOT NULL: PUT sin NucleoBasicoConocimientoSniesId, con null
// responde 400 sin actualizar.
func TestTituloProveedorNaturalPutSinNucleoBasicoConocimientoSniesId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "NucleoBasicoConocimientoSniesId") },
		"null":    func(c map[string]interface{}) { c["NucleoBasicoConocimientoSniesId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionTituloProveedorNatural(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionTituloProveedorNatural, cuerpo)
		})
	}
}

// La columna perfil_id es NOT NULL: POST sin PerfilId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestTituloProveedorNaturalPostSinPerfilId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "PerfilId") },
		"null":    func(c map[string]interface{}) { c["PerfilId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionTituloProveedorNatural(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionTituloProveedorNatural, cuerpo)
		})
	}
}

// La columna perfil_id es NOT NULL: PUT sin PerfilId, con null
// responde 400 sin actualizar.
func TestTituloProveedorNaturalPutSinPerfilId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "PerfilId") },
		"null":    func(c map[string]interface{}) { c["PerfilId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionTituloProveedorNatural(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionTituloProveedorNatural, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestTituloProveedorNaturalPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionTituloProveedorNatural(t)
	cuerpo["NucleoBasicoConocimientoSniesId"] = 0
	cuerpo["PerfilId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionTituloProveedorNatural+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
