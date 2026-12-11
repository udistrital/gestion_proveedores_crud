// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de ProveedorJuridicoController (/v1/proveedor_juridico), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaProveedorJuridico = "/v1/proveedor_juridico"

// ejemploProveedorJuridico retorna la entidad con todos sus campos de ejemplo.
func ejemploProveedorJuridico() *models.ProveedorJuridico {
	return &models.ProveedorJuridico{
		Id:                    1, // El esquema requiere enviar el Id explícitamente.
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
}

func cuerpoProveedorJuridico(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploProveedorJuridico())
}

// TestPostProveedorJuridicoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostProveedorJuridicoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoProveedorJuridico(t)
	delete(cuerpo, "CiudadOrigenId")
	delete(cuerpo, "PaisOrigenId")
	delete(cuerpo, "CodigoPostal")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaProveedorJuridico, cuerpo, []helpers.CampoOpcional{
		{Campo: "CiudadOrigenId", Columna: "ciudad_origen_id", Valor: nil},
		{Campo: "PaisOrigenId", Columna: "pais_origen_id", Valor: nil},
		{Campo: "CodigoPostal", Columna: "codigo_postal", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostProveedorJuridicoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostProveedorJuridicoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoProveedorJuridico(t)
	cuerpo["CiudadOrigenId"] = nil
	cuerpo["PaisOrigenId"] = nil
	cuerpo["CodigoPostal"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaProveedorJuridico, cuerpo, []helpers.CampoOpcional{
		{Campo: "CiudadOrigenId", Columna: "ciudad_origen_id", Valor: nil},
		{Campo: "PaisOrigenId", Columna: "pais_origen_id", Valor: nil},
		{Campo: "CodigoPostal", Columna: "codigo_postal", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostProveedorJuridicoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostProveedorJuridicoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedorJuridico()
	helpers.ProbarPostOpcionales(t, rutaProveedorJuridico, cuerpoProveedorJuridico(t), []helpers.CampoOpcional{
		{Campo: "CiudadOrigenId", Columna: "ciudad_origen_id", Valor: helpers.Desreferenciar(ejemplo.CiudadOrigenId)},
		{Campo: "PaisOrigenId", Columna: "pais_origen_id", Valor: helpers.Desreferenciar(ejemplo.PaisOrigenId)},
		{Campo: "CodigoPostal", Columna: "codigo_postal", Valor: helpers.Desreferenciar(ejemplo.CodigoPostal)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetProveedorJuridicoOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetProveedorJuridicoOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaProveedorJuridico, []helpers.CampoOpcional{
		{Campo: "CiudadOrigenId", Columna: "ciudad_origen_id", Valor: nil},
		{Campo: "PaisOrigenId", Columna: "pais_origen_id", Valor: nil},
		{Campo: "CodigoPostal", Columna: "codigo_postal", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetProveedorJuridicoOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetProveedorJuridicoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedorJuridico()
	helpers.ProbarGetOpcionales(t, rutaProveedorJuridico, []helpers.CampoOpcional{
		{Campo: "CiudadOrigenId", Columna: "ciudad_origen_id", Valor: helpers.Desreferenciar(ejemplo.CiudadOrigenId)},
		{Campo: "PaisOrigenId", Columna: "pais_origen_id", Valor: helpers.Desreferenciar(ejemplo.PaisOrigenId)},
		{Campo: "CodigoPostal", Columna: "codigo_postal", Valor: helpers.Desreferenciar(ejemplo.CodigoPostal)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutProveedorJuridicoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutProveedorJuridicoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoProveedorJuridico(t)
	delete(cuerpo, "CiudadOrigenId")
	delete(cuerpo, "PaisOrigenId")
	delete(cuerpo, "CodigoPostal")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaProveedorJuridico, cuerpo, []helpers.CampoOpcional{
		{Campo: "CiudadOrigenId", Columna: "ciudad_origen_id", Valor: nil, NoEnviada: false},
		{Campo: "PaisOrigenId", Columna: "pais_origen_id", Valor: nil, NoEnviada: false},
		{Campo: "CodigoPostal", Columna: "codigo_postal", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutProveedorJuridicoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutProveedorJuridicoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoProveedorJuridico(t)
	cuerpo["CiudadOrigenId"] = nil
	cuerpo["PaisOrigenId"] = nil
	cuerpo["CodigoPostal"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaProveedorJuridico, cuerpo, []helpers.CampoOpcional{
		{Campo: "CiudadOrigenId", Columna: "ciudad_origen_id", Valor: nil, NoEnviada: false},
		{Campo: "PaisOrigenId", Columna: "pais_origen_id", Valor: nil, NoEnviada: false},
		{Campo: "CodigoPostal", Columna: "codigo_postal", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutProveedorJuridicoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutProveedorJuridicoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedorJuridico()
	helpers.ProbarPutOpcionales(t, rutaProveedorJuridico, cuerpoProveedorJuridico(t), []helpers.CampoOpcional{
		{Campo: "CiudadOrigenId", Columna: "ciudad_origen_id", Valor: helpers.Desreferenciar(ejemplo.CiudadOrigenId)},
		{Campo: "PaisOrigenId", Columna: "pais_origen_id", Valor: helpers.Desreferenciar(ejemplo.PaisOrigenId)},
		{Campo: "CodigoPostal", Columna: "codigo_postal", Valor: helpers.Desreferenciar(ejemplo.CodigoPostal)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
