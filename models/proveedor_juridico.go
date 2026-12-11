package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type ProveedorJuridico struct {
	Id                    int       `orm:"column(id);pk;auto"`
	ProcedenciaEmpresaId  int       `orm:"column(procedencia_empresa_id)"`
	CiudadOrigenId        *int      `orm:"column(ciudad_origen_id);null"`
	PaisOrigenId          *int      `orm:"column(pais_origen_id);null"`
	CodigoPostal          *string   `orm:"column(codigo_postal);null"`
	TipoConformacionId    int       `orm:"column(tipo_conformacion_id)"`
	ExclusividadProducto  bool      `orm:"column(exclusividad_producto)"`
	RegimenContributivo   int       `orm:"column(regimen_contributivo)"`
	Pyme                  bool      `orm:"column(pyme)"`
	RegistroMercantil     bool      `orm:"column(registro_mercantil)"`
	SujetoRetencion       bool      `orm:"column(sujeto_retencion)"`
	AgenteRetenedor       bool      `orm:"column(agente_retenedor)"`
	ResponsableIca        bool      `orm:"column(responsable_ica)"`
	ResponsableIva        bool      `orm:"column(responsable_iva)"`
	Activo                bool      `orm:"column(activo)"`
	FechaCreacion         time.Time `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId     *int      `orm:"column(usuario_creacion_id);null"`
	FechaModificacion     time.Time `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId int       `orm:"column(usuario_modificacion_id);null"`
}

func (t *ProveedorJuridico) TableName() string {
	return "proveedor_juridico"
}

func init() {
	orm.RegisterModel(new(ProveedorJuridico))
}

// AddProveedorJuridico insert a new ProveedorJuridico into database and returns
// last inserted Id on success.
func AddProveedorJuridico(m *ProveedorJuridico) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetProveedorJuridicoById retrieves ProveedorJuridico by Id. Returns error if
// Id doesn't exist
func GetProveedorJuridicoById(id int) (v *ProveedorJuridico, err error) {
	o := orm.NewOrm()
	v = &ProveedorJuridico{Id: id}
	if err = o.Read(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllProveedorJuridico retrieves all ProveedorJuridico matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllProveedorJuridico(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(ProveedorJuridico)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(ProveedorJuridico{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(ProveedorJuridico{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []ProveedorJuridico
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l, fields...); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			// trim unused fields
			for _, v := range l {
				m := make(map[string]interface{})
				val := reflect.ValueOf(v)
				for _, fname := range fields {
					m[fname] = val.FieldByName(fname).Interface()
				}
				ml = append(ml, m)
			}
		}
		return ml, total, nil
	}
	return nil, 0, err
}

// UpdateProveedorJuridico updates ProveedorJuridico by Id and returns error if
// the record to be updated doesn't exist
func UpdateProveedorJuridicoById(m *ProveedorJuridico, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := ProveedorJuridico{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"ProcedenciaEmpresaId", "CiudadOrigenId", "PaisOrigenId", "CodigoPostal",
				"TipoConformacionId", "ExclusividadProducto", "RegimenContributivo", "Pyme",
				"RegistroMercantil", "SujetoRetencion", "AgenteRetenedor", "ResponsableIca", "ResponsableIva",
				"Activo", "FechaModificacion", "UsuarioModificacionId"}
			// usuario_creacion_id solo se asigna cuando el almacenado es null (D1); con valor no cambia (D2)
			if v.UsuarioCreacionId == nil && m.UsuarioCreacionId != nil {
				columnas = append(columnas, "UsuarioCreacionId")
			}
		}
		if num, err = o.Update(m, columnas...); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

// DeleteProveedorJuridico deletes ProveedorJuridico by Id and returns error if
// the record to be deleted doesn't exist
func DeleteProveedorJuridico(id int) (err error) {
	o := orm.NewOrm()
	v := ProveedorJuridico{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&ProveedorJuridico{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
