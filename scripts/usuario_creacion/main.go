// Command usuario_creacion implementa el manejo nullable y actualizable de usuario_creacion_id
// en las entidades cuya tabla tiene esa columna.
//
// Uso:
//
//	go run ./scripts/usuario_creacion            # corrige la raíz actual
//	go run ./scripts/usuario_creacion -raiz ruta # corrige otra raíz
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// archivoSQL es la ruta del script de la base de datos, relativa a la raíz.
const archivoSQL = "database/agora_proveedores.sql"

// columnaUsuario es la columna que habilita la corrección.
const columnaUsuario = "usuario_creacion_id"

// campoModelo es la línea de campo que se inserta en el struct del modelo.
const campoModelo = "UsuarioCreacionId *int `orm:\"column(usuario_creacion_id);null\"`"

// usuarioCreacionRaiz aplica la corrección a modelos y controladores bajo raiz.
func usuarioCreacionRaiz(raiz string, advertir func(string, ...interface{})) error {
	tablasConColumna, err := tablasConUsuarioCreacion(filepath.Join(raiz, archivoSQL))
	if err != nil {
		return err
	}
	entidadTabla, err := corregirModelos(filepath.Join(raiz, "models"), tablasConColumna, advertir)
	if err != nil {
		return err
	}
	return corregirControladores(filepath.Join(raiz, "controllers"), entidadTabla, tablasConColumna, advertir)
}

var reCreateTable = regexp.MustCompile(`(?i)CREATE TABLE\s+(?:"?[\w]+"?\.)?"?([\w]+)"?\s*\(`)

// tablasConUsuarioCreacion retorna el conjunto de tablas cuyo CREATE TABLE declara la columna
// usuario_creacion_id.
func tablasConUsuarioCreacion(ruta string) (map[string]bool, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	res := map[string]bool{}
	var actual string
	for _, linea := range strings.Split(string(datos), "\n") {
		if m := reCreateTable.FindStringSubmatch(linea); m != nil {
			actual = m[1]
			continue
		}
		if actual == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(linea), ")") {
			actual = ""
			continue
		}
		if regexp.MustCompile(`"?` + columnaUsuario + `"?\s`).MatchString(linea) {
			res[actual] = true
		}
	}
	return res, nil
}

// corregirModelos inserta el campo UsuarioCreacionId tras FechaCreacion en los modelos cuya
// tabla tiene la columna. Retorna el mapa entidad (struct) -> tabla.
func corregirModelos(dir string, tablasConColumna map[string]bool, advertir func(string, ...interface{})) (map[string]string, error) {
	entidadTabla := map[string]string{}
	entradas, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return entidadTabla, nil
		}
		return nil, err
	}
	for _, entrada := range entradas {
		nombre := entrada.Name()
		if entrada.IsDir() || !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		ruta := filepath.Join(dir, nombre)
		origen, err := os.ReadFile(ruta)
		if err != nil {
			return nil, err
		}
		fset := token.NewFileSet()
		archivo, err := parser.ParseFile(fset, ruta, origen, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		entidad, tabla, offsetTrasFechaCreacion := inspeccionarModelo(archivo, fset)
		if entidad == "" || tabla == "" {
			continue
		}
		entidadTabla[entidad] = tabla
		if !tablasConColumna[tabla] {
			continue
		}
		if !bytes.Contains(origen, []byte("UsuarioCreacionId")) && offsetTrasFechaCreacion < 0 {
			advertir("%s: no se encontró el campo FechaCreacion; se omite el modelo", nombre)
			continue
		}
		resultado := origen
		if !bytes.Contains(origen, []byte("UsuarioCreacionId")) {
			resultado = insertar(resultado, offsetTrasFechaCreacion, "\n\t"+campoModelo)
		} else {
			reCampo := regexp.MustCompile(`(?m)(\bUsuarioCreacionId[ \t]+)\*?int([ \t]+` + "`orm:\"column(usuario_creacion_id);null\"`" + `)`)
			resultado = reCampo.ReplaceAll(resultado, []byte(`${1}*int${2}`))
		}
		var actualizacionEncontrada bool
		resultado, actualizacionEncontrada = agregarColumnaActualizable(resultado, entidad)
		if !actualizacionEncontrada {
			advertir("%s: no se encontró UsuarioModificacionId en Update%sById; se omite el modelo", nombre, entidad)
		}
		if bytes.Equal(resultado, origen) {
			continue
		}
		formateado, err := format.Source(resultado)
		if err != nil {
			return nil, fmt.Errorf("%s: no se pudo formatear: %w", ruta, err)
		}
		if err := os.WriteFile(ruta, formateado, 0o644); err != nil {
			return nil, err
		}
	}
	return entidadTabla, nil
}

// agregarColumnaActualizable añade UsuarioCreacionId a la lista predeterminada de Update<Entidad>ById.
func agregarColumnaActualizable(origen []byte, entidad string) ([]byte, bool) {
	inicio := bytes.Index(origen, []byte("func Update"+entidad+"ById"))
	if inicio < 0 {
		return origen, false
	}
	finRelativo := bytes.Index(origen[inicio:], []byte("\n}"))
	if finRelativo < 0 {
		return origen, false
	}
	fin := inicio + finRelativo
	funcion := origen[inicio:fin]
	if bytes.Contains(funcion, []byte(`"UsuarioCreacionId"`)) {
		return origen, true
	}
	marcador := []byte(`"UsuarioModificacionId"`)
	indice := bytes.LastIndex(funcion, marcador)
	if indice < 0 {
		return origen, false
	}
	despues := inicio + indice + len(marcador)
	return insertar(origen, despues, `, "UsuarioCreacionId"`), true
}

// inspeccionarModelo retorna el nombre del struct del modelo, su tabla y el offset de byte
// justo tras la línea del campo FechaCreacion (o -1 si no existe).
func inspeccionarModelo(archivo *ast.File, fset *token.FileSet) (entidad, tabla string, offsetTrasFecha int) {
	offsetTrasFecha = -1
	for _, decl := range archivo.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			t := nombreTabla(archivo, ts.Name.Name)
			if t == "" {
				continue
			}
			entidad = ts.Name.Name
			tabla = t
			for _, campo := range st.Fields.List {
				if len(campo.Names) == 1 && campo.Names[0].Name == "FechaCreacion" {
					offsetTrasFecha = fset.Position(campo.End()).Offset
				}
			}
		}
	}
	return entidad, tabla, offsetTrasFecha
}

// nombreTabla retorna el valor devuelto por el método TableName del tipo indicado.
func nombreTabla(archivo *ast.File, tipo string) string {
	var tabla string
	ast.Inspect(archivo, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "TableName" || fn.Recv == nil {
			return true
		}
		if !receptorEs(fn.Recv, tipo) {
			return true
		}
		ast.Inspect(fn.Body, func(m ast.Node) bool {
			if lit, ok := m.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				tabla = strings.Trim(lit.Value, "\"`")
				return false
			}
			return true
		})
		return false
	})
	return tabla
}

// receptorEs indica si el receptor de un método apunta al tipo indicado.
func receptorEs(recv *ast.FieldList, tipo string) bool {
	if recv == nil || len(recv.List) == 0 {
		return false
	}
	switch t := recv.List[0].Type.(type) {
	case *ast.StarExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name == tipo
		}
	case *ast.Ident:
		return t.Name == tipo
	}
	return false
}

// corregirControladores conserva la validación de existencia en el Put para controladores con
// UsuarioCreacionId, sin restringir su valor en Post ni sobrescribirlo en Put.
func corregirControladores(dir string, entidadTabla map[string]string, tablasConColumna map[string]bool, advertir func(string, ...interface{})) error {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entrada := range entradas {
		nombre := entrada.Name()
		if entrada.IsDir() || !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		if nombre == "validacion.go" || nombre == "errores.go" {
			continue
		}
		if err := corregirControlador(filepath.Join(dir, nombre), entidadTabla, tablasConColumna, advertir); err != nil {
			return err
		}
	}
	return nil
}

// corregirControlador aplica los bloques del Post y del Put al controlador indicado.
func corregirControlador(ruta string, entidadTabla map[string]string, tablasConColumna map[string]bool, advertir func(string, ...interface{})) error {
	origen, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	archivo, err := parser.ParseFile(fset, ruta, origen, parser.ParseComments)
	if err != nil {
		return err
	}
	entidad := entidadDeControlador(archivo)
	if entidad == "" {
		return nil
	}
	tabla, ok := entidadTabla[entidad]
	if !ok || !tablasConColumna[tabla] {
		return nil // sin columna: no se toca
	}
	if bytes.Contains(origen, []byte("_, errActual := models.Get"+entidad+"ById(id)")) {
		return nil // ya corregido
	}

	offPut := offsetAntesFechaModificacionPut(archivo, fset)
	if offPut < 0 {
		advertir("%s: Put no tiene el punto de inserción esperado; se omite el bloque del Put", filepath.Base(ruta))
	}

	bloquePut := "\t\t_, errActual := models.Get" + entidad + "ById(id)\n" +
		"\t\tif errActual != nil {\n" +
		"\t\t\tbeeLogger.Log.Error(errActual.Error())\n" +
		"\t\t\tabortarSiBaseNoDisponible(&c.Controller, \"Put\", errActual)\n" +
		"\t\t\tc.Data[\"message\"] = \"Error service Put: The request contains an incorrect parameter or no record exists\"\n" +
		"\t\t\tc.Abort(\"404\")\n" +
		"\t\t}\n"

	// Inserta de atrás hacia adelante.
	type edicion struct {
		offset int
		texto  string
	}
	var edes []edicion
	if offPut >= 0 {
		edes = append(edes, edicion{offPut, bloquePut})
	}
	if len(edes) == 0 {
		return nil
	}
	if edes[0].offset < edes[len(edes)-1].offset {
		edes[0], edes[len(edes)-1] = edes[len(edes)-1], edes[0]
	}
	resultado := origen
	for _, e := range edes {
		resultado = insertar(resultado, e.offset, e.texto)
	}
	formateado, err := format.Source(resultado)
	if err != nil {
		return fmt.Errorf("%s: no se pudo formatear: %w", ruta, err)
	}
	return os.WriteFile(ruta, formateado, 0o644)
}

// offsetTrasActivoTrue retorna el offset tras la sentencia `v.Activo = true` del Post.
func offsetTrasActivoTrue(archivo *ast.File, fset *token.FileSet) int {
	off := -1
	for _, decl := range archivo.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Body == nil || fn.Name.Name != "Post" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
				return true
			}
			if esSelector(assign.Lhs[0], "v", "Activo") {
				if id, ok := assign.Rhs[0].(*ast.Ident); ok && id.Name == "true" {
					off = fset.Position(assign.End()).Offset
					return false
				}
			}
			return true
		})
	}
	return off
}

// offsetAntesFechaModificacionPut retorna el offset justo antes de la sentencia
// `v.FechaModificacion = ...` del Put.
func offsetAntesFechaModificacionPut(archivo *ast.File, fset *token.FileSet) int {
	off := -1
	for _, decl := range archivo.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Body == nil || fn.Name.Name != "Put" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != 1 {
				return true
			}
			if esSelector(assign.Lhs[0], "v", "FechaModificacion") && off < 0 {
				// Inicio de la línea de la sentencia, para insertar antes conservando sangría.
				off = inicioLinea(fset, assign.Pos())
				return false
			}
			return true
		})
	}
	return off
}

// inicioLinea retorna el offset del inicio del contenido (tras la sangría) de la línea que
// contiene pos.
func inicioLinea(fset *token.FileSet, pos token.Pos) int {
	p := fset.Position(pos)
	return p.Offset - (p.Column - 1)
}

// esSelector indica si expr es `base.sel`.
func esSelector(expr ast.Expr, base, sel string) bool {
	s, ok := expr.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != sel {
		return false
	}
	id, ok := s.X.(*ast.Ident)
	return ok && id.Name == base
}

// entidadDeControlador retorna el nombre de la entidad del tipo <Entidad>Controller.
func entidadDeControlador(archivo *ast.File) string {
	for _, decl := range archivo.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if ok && strings.HasSuffix(ts.Name.Name, "Controller") {
				return strings.TrimSuffix(ts.Name.Name, "Controller")
			}
		}
	}
	return ""
}

// insertar devuelve datos con texto insertado en el offset indicado.
func insertar(datos []byte, offset int, texto string) []byte {
	var buf bytes.Buffer
	buf.Write(datos[:offset])
	buf.WriteString(texto)
	buf.Write(datos[offset:])
	return buf.Bytes()
}

func main() {
	raiz := flag.String("raiz", ".", "raíz del repositorio a corregir")
	flag.Parse()
	advertir := func(formato string, args ...interface{}) {
		fmt.Fprintf(os.Stderr, "ADVERTENCIA: "+formato+"\n", args...)
	}
	if err := usuarioCreacionRaiz(*raiz, advertir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("Implementación de usuario_creacion_id completada")
}
