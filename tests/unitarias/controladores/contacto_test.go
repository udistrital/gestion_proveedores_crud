// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de ContactoController (/v1/contacto), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaContacto = "/v1/contacto"

// ejemploContacto retorna la entidad con todos sus campos de ejemplo.
func ejemploContacto() *models.Contacto {
	return &models.Contacto{
		NombreContacto:        helpers.Ptr("Prueba"),
		ValorEspecifico:       "Prueba",
		ProveedorId:           &models.Proveedor{Id: 1},
		TipoCanalContactoId:   1,
		Proposito:             "Prueba",
		Extension:             helpers.Ptr("Prueba"),
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoContacto(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploContacto())
}

// TestPostContactoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostContactoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoContacto(t)
	delete(cuerpo, "NombreContacto")
	delete(cuerpo, "Extension")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaContacto, cuerpo, []helpers.CampoOpcional{
		{Campo: "NombreContacto", Columna: "nombre_contacto", Valor: nil},
		{Campo: "Extension", Columna: "extension", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostContactoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostContactoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoContacto(t)
	cuerpo["NombreContacto"] = nil
	cuerpo["Extension"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaContacto, cuerpo, []helpers.CampoOpcional{
		{Campo: "NombreContacto", Columna: "nombre_contacto", Valor: nil},
		{Campo: "Extension", Columna: "extension", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostContactoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostContactoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploContacto()
	helpers.ProbarPostOpcionales(t, rutaContacto, cuerpoContacto(t), []helpers.CampoOpcional{
		{Campo: "NombreContacto", Columna: "nombre_contacto", Valor: helpers.Desreferenciar(ejemplo.NombreContacto)},
		{Campo: "Extension", Columna: "extension", Valor: helpers.Desreferenciar(ejemplo.Extension)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetContactoOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetContactoOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaContacto, []helpers.CampoOpcional{
		{Campo: "NombreContacto", Columna: "nombre_contacto", Valor: nil},
		{Campo: "Extension", Columna: "extension", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetContactoOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetContactoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploContacto()
	helpers.ProbarGetOpcionales(t, rutaContacto, []helpers.CampoOpcional{
		{Campo: "NombreContacto", Columna: "nombre_contacto", Valor: helpers.Desreferenciar(ejemplo.NombreContacto)},
		{Campo: "Extension", Columna: "extension", Valor: helpers.Desreferenciar(ejemplo.Extension)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutContactoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutContactoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoContacto(t)
	delete(cuerpo, "NombreContacto")
	delete(cuerpo, "Extension")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaContacto, cuerpo, []helpers.CampoOpcional{
		{Campo: "NombreContacto", Columna: "nombre_contacto", Valor: nil, NoEnviada: false},
		{Campo: "Extension", Columna: "extension", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutContactoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutContactoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoContacto(t)
	cuerpo["NombreContacto"] = nil
	cuerpo["Extension"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaContacto, cuerpo, []helpers.CampoOpcional{
		{Campo: "NombreContacto", Columna: "nombre_contacto", Valor: nil, NoEnviada: false},
		{Campo: "Extension", Columna: "extension", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutContactoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutContactoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploContacto()
	helpers.ProbarPutOpcionales(t, rutaContacto, cuerpoContacto(t), []helpers.CampoOpcional{
		{Campo: "NombreContacto", Columna: "nombre_contacto", Valor: helpers.Desreferenciar(ejemplo.NombreContacto)},
		{Campo: "Extension", Columna: "extension", Valor: helpers.Desreferenciar(ejemplo.Extension)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
