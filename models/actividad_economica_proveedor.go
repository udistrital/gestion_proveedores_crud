package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type ActividadEconomicaProveedor struct {
	Id                    int        `orm:"column(id);pk;auto"`
	ProveedorId           *Proveedor `orm:"column(proveedor_id);rel(fk)"`
	ActividadEconomicaId  int        `orm:"column(actividad_economica_id)"`
	Activo                bool       `orm:"column(activo)"`
	FechaCreacion         time.Time  `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId     *int       `orm:"column(usuario_creacion_id);null"`
	FechaModificacion     time.Time  `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId int        `orm:"column(usuario_modificacion_id);null"`
}

func (t *ActividadEconomicaProveedor) TableName() string {
	return "actividad_economica_proveedor"
}

func init() {
	orm.RegisterModel(new(ActividadEconomicaProveedor))
}

// AddActividadEconomicaProveedor insert a new ActividadEconomicaProveedor into database and returns
// last inserted Id on success.
func AddActividadEconomicaProveedor(m *ActividadEconomicaProveedor) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetActividadEconomicaProveedorById retrieves ActividadEconomicaProveedor by Id. Returns error if
// Id doesn't exist
func GetActividadEconomicaProveedorById(id int) (v *ActividadEconomicaProveedor, err error) {
	o := orm.NewOrm()
	v = &ActividadEconomicaProveedor{}
	// RelatedSel expande las FK, igual que en GetAllActividadEconomicaProveedor
	if err = o.QueryTable(new(ActividadEconomicaProveedor)).Filter("Id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllActividadEconomicaProveedor retrieves all ActividadEconomicaProveedor matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllActividadEconomicaProveedor(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(ActividadEconomicaProveedor)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(ActividadEconomicaProveedor{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(ActividadEconomicaProveedor{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []ActividadEconomicaProveedor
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

// UpdateActividadEconomicaProveedor updates ActividadEconomicaProveedor by Id and returns error if
// the record to be updated doesn't exist
func UpdateActividadEconomicaProveedorById(m *ActividadEconomicaProveedor, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := ActividadEconomicaProveedor{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"ProveedorId", "ActividadEconomicaId", "Activo", "FechaModificacion",
				"UsuarioModificacionId"}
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

// DeleteActividadEconomicaProveedor deletes ActividadEconomicaProveedor by Id and returns error if
// the record to be deleted doesn't exist
func DeleteActividadEconomicaProveedor(id int) (err error) {
	o := orm.NewOrm()
	v := ActividadEconomicaProveedor{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&ActividadEconomicaProveedor{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
