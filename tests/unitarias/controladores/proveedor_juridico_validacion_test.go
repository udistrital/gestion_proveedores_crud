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
// ProveedorJuridicoController (/v1/proveedor_juridico), sin base de datos.

const rutaValidacionProveedorJuridico = "/v1/proveedor_juridico"

// cuerpoValidacionProveedorJuridico retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionProveedorJuridico(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.ProveedorJuridico{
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
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorJuridicoGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionProveedorJuridico, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorJuridicoPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionProveedorJuridico, helpers.JSON(t, cuerpoValidacionProveedorJuridico(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestProveedorJuridicoDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionProveedorJuridico, "")
}

// La columna procedencia_empresa_id es NOT NULL: POST sin ProcedenciaEmpresaId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinProcedenciaEmpresaId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ProcedenciaEmpresaId") },
		"null":    func(c map[string]interface{}) { c["ProcedenciaEmpresaId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna procedencia_empresa_id es NOT NULL: PUT sin ProcedenciaEmpresaId, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinProcedenciaEmpresaId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ProcedenciaEmpresaId") },
		"null":    func(c map[string]interface{}) { c["ProcedenciaEmpresaId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna tipo_conformacion_id es NOT NULL: POST sin TipoConformacionId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinTipoConformacionId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoConformacionId") },
		"null":    func(c map[string]interface{}) { c["TipoConformacionId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna tipo_conformacion_id es NOT NULL: PUT sin TipoConformacionId, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinTipoConformacionId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoConformacionId") },
		"null":    func(c map[string]interface{}) { c["TipoConformacionId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna exclusividad_producto es NOT NULL: POST sin ExclusividadProducto, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinExclusividadProducto(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ExclusividadProducto") },
		"null":    func(c map[string]interface{}) { c["ExclusividadProducto"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna exclusividad_producto es NOT NULL: PUT sin ExclusividadProducto, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinExclusividadProducto(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ExclusividadProducto") },
		"null":    func(c map[string]interface{}) { c["ExclusividadProducto"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna regimen_contributivo es NOT NULL: POST sin RegimenContributivo, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinRegimenContributivo(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "RegimenContributivo") },
		"null":    func(c map[string]interface{}) { c["RegimenContributivo"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna regimen_contributivo es NOT NULL: PUT sin RegimenContributivo, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinRegimenContributivo(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "RegimenContributivo") },
		"null":    func(c map[string]interface{}) { c["RegimenContributivo"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna pyme es NOT NULL: POST sin Pyme, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinPyme(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "Pyme") },
		"null":    func(c map[string]interface{}) { c["Pyme"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna pyme es NOT NULL: PUT sin Pyme, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinPyme(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "Pyme") },
		"null":    func(c map[string]interface{}) { c["Pyme"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna registro_mercantil es NOT NULL: POST sin RegistroMercantil, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinRegistroMercantil(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "RegistroMercantil") },
		"null":    func(c map[string]interface{}) { c["RegistroMercantil"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna registro_mercantil es NOT NULL: PUT sin RegistroMercantil, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinRegistroMercantil(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "RegistroMercantil") },
		"null":    func(c map[string]interface{}) { c["RegistroMercantil"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna sujeto_retencion es NOT NULL: POST sin SujetoRetencion, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinSujetoRetencion(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "SujetoRetencion") },
		"null":    func(c map[string]interface{}) { c["SujetoRetencion"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna sujeto_retencion es NOT NULL: PUT sin SujetoRetencion, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinSujetoRetencion(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "SujetoRetencion") },
		"null":    func(c map[string]interface{}) { c["SujetoRetencion"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna agente_retenedor es NOT NULL: POST sin AgenteRetenedor, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinAgenteRetenedor(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "AgenteRetenedor") },
		"null":    func(c map[string]interface{}) { c["AgenteRetenedor"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna agente_retenedor es NOT NULL: PUT sin AgenteRetenedor, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinAgenteRetenedor(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "AgenteRetenedor") },
		"null":    func(c map[string]interface{}) { c["AgenteRetenedor"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna responsable_ica es NOT NULL: POST sin ResponsableIca, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinResponsableIca(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ResponsableIca") },
		"null":    func(c map[string]interface{}) { c["ResponsableIca"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna responsable_ica es NOT NULL: PUT sin ResponsableIca, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinResponsableIca(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ResponsableIca") },
		"null":    func(c map[string]interface{}) { c["ResponsableIca"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna responsable_iva es NOT NULL: POST sin ResponsableIva, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestProveedorJuridicoPostSinResponsableIva(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ResponsableIva") },
		"null":    func(c map[string]interface{}) { c["ResponsableIva"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// La columna responsable_iva es NOT NULL: PUT sin ResponsableIva, con null
// responde 400 sin actualizar.
func TestProveedorJuridicoPutSinResponsableIva(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ResponsableIva") },
		"null":    func(c map[string]interface{}) { c["ResponsableIva"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionProveedorJuridico(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionProveedorJuridico, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestProveedorJuridicoPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionProveedorJuridico(t)
	cuerpo["ProcedenciaEmpresaId"] = 0
	cuerpo["TipoConformacionId"] = 0
	cuerpo["ExclusividadProducto"] = false
	cuerpo["RegimenContributivo"] = 0
	cuerpo["Pyme"] = false
	cuerpo["RegistroMercantil"] = false
	cuerpo["SujetoRetencion"] = false
	cuerpo["AgenteRetenedor"] = false
	cuerpo["ResponsableIca"] = false
	cuerpo["ResponsableIva"] = false
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionProveedorJuridico+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
