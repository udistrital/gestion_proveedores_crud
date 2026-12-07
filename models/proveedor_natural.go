package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type ProveedorNatural struct {
	Id                                int       `orm:"column(id);pk;auto"`
	PaisNacimientoId                  int       `orm:"column(pais_nacimiento_id)"`
	Cargo                             *string   `orm:"column(cargo);null"`
	MedicinaPrepagada                 *bool     `orm:"column(medicina_prepagada);null"`
	ValorUvtPrepagada                 *float64  `orm:"column(valor_uvt_prepagada);null"`
	InteresViviendaAfc                *float64  `orm:"column(interes_vivienda_afc);null"`
	DependienteHijoMejorEdad          *bool     `orm:"column(dependiente_hijo_mejor_edad);null"`
	DependienteHijoMenos23Estudiando  *bool     `orm:"column(dependiente_hijo_menos23_estudiando);null"`
	DependienteHijoMas23Discapacitado *bool     `orm:"column(dependiente_hijo_mas23_discapacitado);null"`
	DependienteConyuge                *bool     `orm:"column(dependiente_conyuge);null"`
	DependientePadreOHermano          *bool     `orm:"column(dependiente_padre_o_hermano);null"`
	Pensionado                        *bool     `orm:"column(pensionado);null"`
	ValorAfc                          *float64  `orm:"column(valor_afc);null"`
	ResponsableIva                    *bool     `orm:"column(responsable_iva);null"`
	ResideColombia                    *bool     `orm:"column(reside_colombia);null"`
	PensionVoluntaria                 *bool     `orm:"column(pension_voluntaria);null"`
	ValorPensionVoluntaria            *float64  `orm:"column(valor_pension_voluntaria);null"`
	ExperienciaLaboral                *int      `orm:"column(experiencia_laboral);null"`
	ExperienciaProfesional            *int      `orm:"column(experiencia_profesional);null"`
	Activo                            bool      `orm:"column(activo)"`
	FechaCreacion                     time.Time `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId                 *int      `orm:"column(usuario_creacion_id);null"`
	FechaModificacion                 time.Time `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId             int       `orm:"column(usuario_modificacion_id);null"`
}

func (t *ProveedorNatural) TableName() string {
	return "proveedor_natural"
}

func init() {
	orm.RegisterModel(new(ProveedorNatural))
}

// AddProveedorNatural insert a new ProveedorNatural into database and returns
// last inserted Id on success.
func AddProveedorNatural(m *ProveedorNatural) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetProveedorNaturalById retrieves ProveedorNatural by Id. Returns error if
// Id doesn't exist
func GetProveedorNaturalById(id int) (v *ProveedorNatural, err error) {
	o := orm.NewOrm()
	v = &ProveedorNatural{Id: id}
	if err = o.Read(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllProveedorNatural retrieves all ProveedorNatural matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllProveedorNatural(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(ProveedorNatural)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(ProveedorNatural{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(ProveedorNatural{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []ProveedorNatural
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

// UpdateProveedorNatural updates ProveedorNatural by Id and returns error if
// the record to be updated doesn't exist
func UpdateProveedorNaturalById(m *ProveedorNatural, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := ProveedorNatural{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"PaisNacimientoId", "Cargo", "MedicinaPrepagada", "ValorUvtPrepagada",
				"InteresViviendaAfc", "DependienteHijoMejorEdad", "DependienteHijoMenos23Estudiando",
				"DependienteHijoMas23Discapacitado", "DependienteConyuge", "DependientePadreOHermano",
				"Pensionado", "ValorAfc", "ResponsableIva", "ResideColombia", "PensionVoluntaria",
				"ValorPensionVoluntaria", "ExperienciaLaboral", "ExperienciaProfesional", "Activo",
				"FechaModificacion", "UsuarioModificacionId"}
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

// DeleteProveedorNatural deletes ProveedorNatural by Id and returns error if
// the record to be deleted doesn't exist
func DeleteProveedorNatural(id int) (err error) {
	o := orm.NewOrm()
	v := ProveedorNatural{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&ProveedorNatural{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
