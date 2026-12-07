package models

import (
	"fmt"

	"github.com/astaxie/beego/orm"
)

type Proveedor struct {
	Id                    int
	DescripcionPortafolio string
	Activo                bool
	UsuarioCreacionId     *int `orm:"column(usuario_creacion_id);null"`
	UsuarioModificacionId int
}

// UpdateProveedorById updates Proveedor by Id and returns error if
// the record to be updated doesn't exist
func UpdateProveedorById(m *Proveedor, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := Proveedor{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"DescripcionPortafolio", "Activo",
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
