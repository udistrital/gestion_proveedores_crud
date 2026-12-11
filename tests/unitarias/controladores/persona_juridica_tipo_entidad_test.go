// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de PersonaJuridicaTipoEntidadController (/v1/persona_juridica_tipo_entidad), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaPersonaJuridicaTipoEntidad = "/v1/persona_juridica_tipo_entidad"

// ejemploPersonaJuridicaTipoEntidad retorna la entidad con todos sus campos de ejemplo.
func ejemploPersonaJuridicaTipoEntidad() *models.PersonaJuridicaTipoEntidad {
	return &models.PersonaJuridicaTipoEntidad{
		NombrePerfilEntidad:   helpers.Ptr("Prueba"),
		TipoEntidadId:         1,
		PersonaJuridicaId:     &models.ProveedorJuridico{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoPersonaJuridicaTipoEntidad(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploPersonaJuridicaTipoEntidad())
}

// TestPostPersonaJuridicaTipoEntidadOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostPersonaJuridicaTipoEntidadOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoPersonaJuridicaTipoEntidad(t)
	delete(cuerpo, "NombrePerfilEntidad")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaPersonaJuridicaTipoEntidad, cuerpo, []helpers.CampoOpcional{
		{Campo: "NombrePerfilEntidad", Columna: "nombre_perfil_entidad", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostPersonaJuridicaTipoEntidadOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostPersonaJuridicaTipoEntidadOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoPersonaJuridicaTipoEntidad(t)
	cuerpo["NombrePerfilEntidad"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaPersonaJuridicaTipoEntidad, cuerpo, []helpers.CampoOpcional{
		{Campo: "NombrePerfilEntidad", Columna: "nombre_perfil_entidad", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostPersonaJuridicaTipoEntidadOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostPersonaJuridicaTipoEntidadOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploPersonaJuridicaTipoEntidad()
	helpers.ProbarPostOpcionales(t, rutaPersonaJuridicaTipoEntidad, cuerpoPersonaJuridicaTipoEntidad(t), []helpers.CampoOpcional{
		{Campo: "NombrePerfilEntidad", Columna: "nombre_perfil_entidad", Valor: helpers.Desreferenciar(ejemplo.NombrePerfilEntidad)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetPersonaJuridicaTipoEntidadOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetPersonaJuridicaTipoEntidadOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaPersonaJuridicaTipoEntidad, []helpers.CampoOpcional{
		{Campo: "NombrePerfilEntidad", Columna: "nombre_perfil_entidad", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetPersonaJuridicaTipoEntidadOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetPersonaJuridicaTipoEntidadOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploPersonaJuridicaTipoEntidad()
	helpers.ProbarGetOpcionales(t, rutaPersonaJuridicaTipoEntidad, []helpers.CampoOpcional{
		{Campo: "NombrePerfilEntidad", Columna: "nombre_perfil_entidad", Valor: helpers.Desreferenciar(ejemplo.NombrePerfilEntidad)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutPersonaJuridicaTipoEntidadOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutPersonaJuridicaTipoEntidadOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoPersonaJuridicaTipoEntidad(t)
	delete(cuerpo, "NombrePerfilEntidad")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaPersonaJuridicaTipoEntidad, cuerpo, []helpers.CampoOpcional{
		{Campo: "NombrePerfilEntidad", Columna: "nombre_perfil_entidad", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutPersonaJuridicaTipoEntidadOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutPersonaJuridicaTipoEntidadOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoPersonaJuridicaTipoEntidad(t)
	cuerpo["NombrePerfilEntidad"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaPersonaJuridicaTipoEntidad, cuerpo, []helpers.CampoOpcional{
		{Campo: "NombrePerfilEntidad", Columna: "nombre_perfil_entidad", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutPersonaJuridicaTipoEntidadOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutPersonaJuridicaTipoEntidadOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploPersonaJuridicaTipoEntidad()
	helpers.ProbarPutOpcionales(t, rutaPersonaJuridicaTipoEntidad, cuerpoPersonaJuridicaTipoEntidad(t), []helpers.CampoOpcional{
		{Campo: "NombrePerfilEntidad", Columna: "nombre_perfil_entidad", Valor: helpers.Desreferenciar(ejemplo.NombrePerfilEntidad)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
