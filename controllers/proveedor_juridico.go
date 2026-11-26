package controllers

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/beego/beego/v2/client/orm"
	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/utils_oas/time_bogota"

	beeLogger "github.com/beego/bee/v2/logger"
	beego "github.com/beego/beego/v2/server/web"
)

// ProveedorJuridicoController operations for ProveedorJuridico
type ProveedorJuridicoController struct {
	beego.Controller
}

// URLMapping ...
func (c *ProveedorJuridicoController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Delete", c.Delete)
	c.Mapping("Patch", c.Patch)
}

// Post ...
// @Title Post
// @Description create ProveedorJuridico
// @Param	body		body 	models.ProveedorJuridico	true		"body for ProveedorJuridico content"
// @Success 201 {int} models.ProveedorJuridico
// @Failure 400 the request contains incorrect syntax
// @router / [post]
func (c *ProveedorJuridicoController) Post() {
	var v models.ProveedorJuridico
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if v.Id <= 0 {
			c.Data["message"] = "Error service POST: Id must be a positive Id of an existing proveedor"
			c.Abort("400")
			c.ServeJSON()
			return
		}

		if _, err := models.GetProveedorById(v.Id); err != nil {
			beeLogger.Log.Error(err.Error())

			if errors.Is(err, orm.ErrNoRows) {
				c.Data["message"] = "Error service POST: The referenced proveedor does not exist"
				c.Abort("400")
			} else {
				c.Data["message"] = "Error service POST: database query failed"
				c.Abort("500")
			}

			c.ServeJSON()
			return
		}

		v.Activo = true
		v.FechaCreacion = time_bogota.Tiempo_bogota()
		v.FechaModificacion = time_bogota.Tiempo_bogota()
		if _, err := models.AddProveedorJuridico(&v); err == nil {
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = map[string]interface{}{"Success": true, "Status": "201", "Message": "Registration successful", "Data": v}
		} else {
			beeLogger.Log.Error(err.Error())
			c.Data["message"] = "Error service POST: database insert failed"
			c.Abort("500")
		}
	} else {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service POST: The request contains an incorrect data type or an invalid parameter"
		c.Abort("400")
	}
	c.ServeJSON()
}

// GetOne ...
// @Title Get One
// @Description get ProveedorJuridico by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.ProveedorJuridico
// @Failure 404 not found resource
// @router /:id [get]
func (c *ProveedorJuridicoController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v, err := models.GetProveedorJuridicoById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service GetOne: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	} else {
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Request successful", "Data": v}
	}
	c.ServeJSON()
}

// GetAll ...
// @Title Get All
// @Description get ProveedorJuridico
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.ProveedorJuridico
// @Failure 404 not found resource
// @router / [get]
func (c *ProveedorJuridicoController) GetAll() {
	var fields []string
	var sortby []string
	var order []string
	var query = make(map[string]string)
	var limit int64 = 10
	var offset int64

	// fields: col1,col2,entity.col3
	if v := c.GetString("fields"); v != "" {
		fields = strings.Split(v, ",")
	}
	// limit: 10 (default is 10)
	if v, err := c.GetInt64("limit"); err == nil {
		limit = v
	}
	// offset: 0 (default is 0)
	if v, err := c.GetInt64("offset"); err == nil {
		offset = v
	}
	// sortby: col1,col2
	if v := c.GetString("sortby"); v != "" {
		sortby = strings.Split(v, ",")
	}
	// order: desc,asc
	if v := c.GetString("order"); v != "" {
		order = strings.Split(v, ",")
	}
	// query: k:v,k:v
	if v := c.GetString("query"); v != "" {
		for _, cond := range strings.Split(v, ",") {
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				c.Ctx.Output.SetStatus(400)
				c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service GetAll: invalid query parameter. Expected format: query=campo:valor,campo2:valor2", "Data": nil}
				c.ServeJSON()
				return
			}
			k, v := kv[0], kv[1]
			query[k] = v
		}
	}

	l, err := models.GetAllProveedorJuridico(query, fields, sortby, order, offset, limit)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service GetAll: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	} else {
		if l == nil {
			l = []interface{}{}
		}
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Request successful", "Data": l}
	}
	c.ServeJSON()
}

// Put ...
// @Title Put
// @Description update the ProveedorJuridico
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.ProveedorJuridico	true		"body for ProveedorJuridico content"
// @Success 200 {object} models.ProveedorJuridico
// @Failure 400 the request contains incorrect syntax
// @router /:id [put]
func (c *ProveedorJuridicoController) Put() {
	id, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || id <= 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "400",
			"Message": "Error service Put: invalid proveedor juridico ID",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	existing, err := models.GetProveedorJuridicoById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		status := 500
		message := "Error service Put: database query failed"
		if errors.Is(err, orm.ErrNoRows) {
			status = 404
			message = "Error service Put: proveedor juridico not found"
		}
		c.Ctx.Output.SetStatus(status)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": strconv.Itoa(status),
			"Message": message, "Data": nil,
		}
		c.ServeJSON()
		return
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &payload); err != nil || len(payload) == 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "400",
			"Message": "Error service Put: invalid or empty JSON body",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	goFields := map[string]string{
		"id":                     "Id",
		"procedenciaempresaid":   "ProcedenciaEmpresaId",
		"procedencia_empresa_id": "ProcedenciaEmpresaId",
		"ciudadorigenid":         "CiudadOrigenId",
		"ciudad_origen_id":       "CiudadOrigenId",
		"paisorigenid":           "PaisOrigenId",
		"pais_origen_id":         "PaisOrigenId",
		"codigopostal":           "CodigoPostal",
		"codigo_postal":          "CodigoPostal",
		"tipoconformacionid":     "TipoConformacionId",
		"tipo_conformacion_id":   "TipoConformacionId",
		"exclusividadproducto":   "ExclusividadProducto",
		"exclusividad_producto":  "ExclusividadProducto",
		"regimencontributivo":    "RegimenContributivo",
		"regimen_contributivo":   "RegimenContributivo",
		"pyme":                   "Pyme",
		"registromercantil":      "RegistroMercantil",
		"registro_mercantil":     "RegistroMercantil",
		"sujetoretencion":        "SujetoRetencion",
		"sujeto_retencion":       "SujetoRetencion",
		"agenteretenedor":        "AgenteRetenedor",
		"agente_retenedor":       "AgenteRetenedor",
		"responsableica":         "ResponsableIca",
		"responsable_ica":        "ResponsableIca",
		"responsableiva":         "ResponsableIva",
		"responsable_iva":        "ResponsableIva",
	}

	protectedFields := map[string]bool{
		"activo":        true,
		"fechacreacion": true, "fecha_creacion": true,
		"fechamodificacion": true, "fecha_modificacion": true,
		"usuariomodificacionid": true, "usuario_modificacion_id": true,
	}

	canonicalPayload := make(map[string]json.RawMessage)
	seenFields := make(map[string]bool)

	for key, rawValue := range payload {
		normalized := strings.ToLower(key)

		if protectedFields[normalized] {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false, "Status": "400",
				"Message": "Error service Put: field cannot be modified: " + key,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		field, allowed := goFields[normalized]
		if !allowed {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false, "Status": "400",
				"Message": "Error service Put: unknown field: " + key,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		if strings.TrimSpace(string(rawValue)) == "null" {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false, "Status": "400",
				"Message": "Error service Put: null values are not allowed",
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		if field == "Id" {
			var bodyID int
			if err := json.Unmarshal(rawValue, &bodyID); err != nil || bodyID != id {
				c.Ctx.Output.SetStatus(400)
				c.Data["json"] = map[string]interface{}{
					"Success": false, "Status": "400",
					"Message": "Error service Put: the ID cannot be modified",
					"Data":    nil,
				}
				c.ServeJSON()
				return
			}
			continue
		}

		if seenFields[field] {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false, "Status": "400",
				"Message": "Error service Put: duplicated field: " + field,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		seenFields[field] = true
		canonicalPayload[field] = rawValue
	}

	canonicalJSON, err := json.Marshal(canonicalPayload)
	if err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "400",
			"Message": "Error service Put: invalid JSON fields",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	fechaCreacionOriginal := existing.FechaCreacion
	if err := json.Unmarshal(canonicalJSON, existing); err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "400",
			"Message": "Error service Put: invalid field value or data type",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	existing.Id = id
	existing.FechaCreacion = fechaCreacionOriginal
	existing.FechaModificacion = time_bogota.Tiempo_bogota()

	if err := models.UpdateProveedorJuridicoById(existing); err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "500",
			"Message": "Error service Put: update failed",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	updated, err := models.GetProveedorJuridicoById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "500",
			"Message": "Error service Put: could not retrieve updated record",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	c.Ctx.Output.SetStatus(200)
	c.Data["json"] = map[string]interface{}{
		"Success": true, "Status": "200",
		"Message": "Update successful", "Data": updated,
	}
	c.ServeJSON()
}

func (c *ProveedorJuridicoController) Delete() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v := models.ProveedorJuridico{Id: id}
	v.Activo = false
	v.FechaModificacion = time_bogota.Tiempo_bogota()
	if err := models.UpdateProveedorJuridicoById(&v); err == nil {
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Update successful", "Data": v}
	} else {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service Put: The request contains an incorrect data type or an invalid parameter"
		c.Abort("400")
	}
	c.ServeJSON()
}

// Patch partially updates a ProveedorJuridico record.
// @Title Patch
// @Description partially update ProveedorJuridico
// @Param id path string true "The id to update"
// @Param body body object true "Fields to update"
// @Success 200 {object} models.ProveedorJuridico
// @Failure 400 invalid request
// @Failure 404 record not found
// @router /:id [patch]
func (c *ProveedorJuridicoController) Patch() {
	id, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || id <= 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "400",
			"Message": "Error service Patch: invalid proveedor juridico ID",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &payload); err != nil || len(payload) == 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "400",
			"Message": "Error service Patch: invalid or empty JSON body",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	patchFields := map[string]string{
		"ProcedenciaEmpresaId":   "procedencia_empresa_id",
		"procedencia_empresa_id": "procedencia_empresa_id",
		"CiudadOrigenId":         "ciudad_origen_id",
		"ciudad_origen_id":       "ciudad_origen_id",
		"PaisOrigenId":           "pais_origen_id",
		"pais_origen_id":         "pais_origen_id",
		"CodigoPostal":           "codigo_postal",
		"codigo_postal":          "codigo_postal",
		"TipoConformacionId":     "tipo_conformacion_id",
		"tipo_conformacion_id":   "tipo_conformacion_id",
		"ExclusividadProducto":   "exclusividad_producto",
		"exclusividad_producto":  "exclusividad_producto",
		"RegimenContributivo":    "regimen_contributivo",
		"regimen_contributivo":   "regimen_contributivo",
		"Pyme":                   "pyme",
		"pyme":                   "pyme",
		"RegistroMercantil":      "registro_mercantil",
		"registro_mercantil":     "registro_mercantil",
		"SujetoRetencion":        "sujeto_retencion",
		"sujeto_retencion":       "sujeto_retencion",
		"AgenteRetenedor":        "agente_retenedor",
		"agente_retenedor":       "agente_retenedor",
		"ResponsableIca":         "responsable_ica",
		"responsable_ica":        "responsable_ica",
		"ResponsableIva":         "responsable_iva",
		"responsable_iva":        "responsable_iva",
	}

	goFields := map[string]string{
		"procedencia_empresa_id": "ProcedenciaEmpresaId",
		"ciudad_origen_id":       "CiudadOrigenId",
		"pais_origen_id":         "PaisOrigenId",
		"codigo_postal":          "CodigoPostal",
		"tipo_conformacion_id":   "TipoConformacionId",
		"exclusividad_producto":  "ExclusividadProducto",
		"regimen_contributivo":   "RegimenContributivo",
		"pyme":                   "Pyme",
		"registro_mercantil":     "RegistroMercantil",
		"sujeto_retencion":       "SujetoRetencion",
		"agente_retenedor":       "AgenteRetenedor",
		"responsable_ica":        "ResponsableIca",
		"responsable_iva":        "ResponsableIva",
	}

	canonicalPayload := make(map[string]json.RawMessage)
	columns := make([]string, 0, len(payload))
	seenColumns := make(map[string]bool)

	for key, rawValue := range payload {
		column, allowed := patchFields[key]
		if !allowed {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false, "Status": "400",
				"Message": "Error service Patch: field not allowed: " + key,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		if strings.TrimSpace(string(rawValue)) == "null" {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false, "Status": "400",
				"Message": "Error service Patch: null values are not allowed",
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		if seenColumns[column] {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false, "Status": "400",
				"Message": "Error service Patch: duplicated field: " + column,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		seenColumns[column] = true
		canonicalPayload[goFields[column]] = rawValue
		columns = append(columns, column)
	}

	existing, err := models.GetProveedorJuridicoById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		status := 500
		message := "Error service Patch: database query failed"
		if errors.Is(err, orm.ErrNoRows) {
			status = 404
			message = "Error service Patch: proveedor juridico not found"
		}
		c.Ctx.Output.SetStatus(status)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": strconv.Itoa(status),
			"Message": message, "Data": nil,
		}
		c.ServeJSON()
		return
	}

	canonicalJSON, err := json.Marshal(canonicalPayload)
	if err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "400",
			"Message": "Error service Patch: invalid JSON fields",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	if err := json.Unmarshal(canonicalJSON, existing); err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "400",
			"Message": "Error service Patch: invalid field value or data type",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	existing.FechaModificacion = time_bogota.Tiempo_bogota()
	columns = append(columns, "fecha_modificacion")

	if err := models.UpdateProveedorJuridicoFields(existing, columns); err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "500",
			"Message": "Error service Patch: update failed",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	updated, err := models.GetProveedorJuridicoById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false, "Status": "500",
			"Message": "Error service Patch: could not retrieve updated record",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	c.Ctx.Output.SetStatus(200)
	c.Data["json"] = map[string]interface{}{
		"Success": true, "Status": "200",
		"Message": "Update successful", "Data": updated,
	}
	c.ServeJSON()
}
