// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de RepresentacionController (/v1/representacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaRepresentacion = "/v1/representacion"

// ejemploRepresentacion retorna la entidad con todos sus campos de ejemplo.
func ejemploRepresentacion() *models.Representacion {
	return &models.Representacion{
		ProveedorId:           &models.Proveedor{Id: 1},
		RepresentanteId:       1,
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoRepresentacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploRepresentacion())
}

// TestPostRepresentacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostRepresentacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRepresentacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaRepresentacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostRepresentacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostRepresentacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRepresentacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaRepresentacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostRepresentacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostRepresentacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRepresentacion()
	helpers.ProbarPostOpcionales(t, rutaRepresentacion, cuerpoRepresentacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetRepresentacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetRepresentacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaRepresentacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetRepresentacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetRepresentacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRepresentacion()
	helpers.ProbarGetOpcionales(t, rutaRepresentacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutRepresentacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutRepresentacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRepresentacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaRepresentacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutRepresentacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutRepresentacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRepresentacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaRepresentacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutRepresentacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutRepresentacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRepresentacion()
	helpers.ProbarPutOpcionales(t, rutaRepresentacion, cuerpoRepresentacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
