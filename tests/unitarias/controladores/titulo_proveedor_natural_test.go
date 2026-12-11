// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de TituloProveedorNaturalController (/v1/titulo_proveedor_natural), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaTituloProveedorNatural = "/v1/titulo_proveedor_natural"

// ejemploTituloProveedorNatural retorna la entidad con todos sus campos de ejemplo.
func ejemploTituloProveedorNatural() *models.TituloProveedorNatural {
	return &models.TituloProveedorNatural{
		TituloObtenido:                  "Prueba",
		NucleoBasicoConocimientoSniesId: 1,
		ProveedorId:                     &models.Proveedor{Id: 1},
		PerfilId:                        1,
		UsuarioCreacionId:               helpers.Ptr(1),
		UsuarioModificacionId:           1,
	}
}

func cuerpoTituloProveedorNatural(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploTituloProveedorNatural())
}

// TestPostTituloProveedorNaturalOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostTituloProveedorNaturalOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoTituloProveedorNatural(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaTituloProveedorNatural, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostTituloProveedorNaturalOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostTituloProveedorNaturalOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoTituloProveedorNatural(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaTituloProveedorNatural, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostTituloProveedorNaturalOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostTituloProveedorNaturalOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploTituloProveedorNatural()
	helpers.ProbarPostOpcionales(t, rutaTituloProveedorNatural, cuerpoTituloProveedorNatural(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetTituloProveedorNaturalOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetTituloProveedorNaturalOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaTituloProveedorNatural, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetTituloProveedorNaturalOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetTituloProveedorNaturalOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploTituloProveedorNatural()
	helpers.ProbarGetOpcionales(t, rutaTituloProveedorNatural, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutTituloProveedorNaturalOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutTituloProveedorNaturalOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoTituloProveedorNatural(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaTituloProveedorNatural, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutTituloProveedorNaturalOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutTituloProveedorNaturalOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoTituloProveedorNatural(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaTituloProveedorNatural, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutTituloProveedorNaturalOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutTituloProveedorNaturalOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploTituloProveedorNatural()
	helpers.ProbarPutOpcionales(t, rutaTituloProveedorNatural, cuerpoTituloProveedorNatural(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
