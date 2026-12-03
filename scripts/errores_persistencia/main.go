// Command errores_persistencia agrega la detección de base de datos no disponible a los
// controladores generados con beego. En el manejo de error de Post, GetOne, GetAll, Put y
// Delete inserta la llamada a abortarSiBaseNoDisponible, que responde 500 cuando la base no
// está disponible; corrige además el mensaje de error del Delete. Deposita
// controllers/errores.go con las funciones de apoyo si no existe.
//
// Uso:
//
//	go run ./scripts/errores_persistencia            # corrige la raíz actual
//	go run ./scripts/errores_persistencia -raiz ruta # corrige otra raíz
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
	"sort"
	"strings"
)

// metodosObjetivo son los métodos del controlador donde se maneja el error de persistencia.
var metodosObjetivo = map[string]bool{
	"Post": true, "GetOne": true, "GetAll": true, "Put": true, "Delete": true,
}

// plantillaErrores es el contenido de controllers/errores.go que se deposita.
const plantillaErrores = `package controllers

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"net"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/lib/pq"
)

// abortarSiBaseNoDisponible responde 500 cuando err indica que la base de datos no está
// disponible (caída, sin conexión o sin recursos). Los demás errores (registro
// inexistente, datos inválidos, restricciones) no se modifican: el llamador responde
// 400 o 404 como antes.
func abortarSiBaseNoDisponible(c *beego.Controller, servicio string, err error) {
	if baseNoDisponible(err) {
		c.Data["message"] = "Error service " + servicio + ": The database is not available"
		c.Abort("500")
	}
}

// baseNoDisponible indica si err es un error de conexión con la base de datos y no de los
// datos de la petición.
func baseNoDisponible(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, driver.ErrBadConn) || errors.Is(err, sql.ErrConnDone) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	// Conexión rechazada, cortada o sin respuesta del servidor
	var errRed net.Error
	if errors.As(err, &errRed) {
		return true
	}
	// Clases SQLSTATE de PostgreSQL: 08 excepción de conexión, 53 recursos insuficientes,
	// 57 intervención del operador (p. ej. la base se está apagando), 58 error del sistema
	// y XX error interno
	var errPq *pq.Error
	if errors.As(err, &errPq) && len(errPq.SQLState()) >= 2 {
		switch errPq.SQLState()[:2] {
		case "08", "53", "57", "58", "XX":
			return true
		}
	}
	return false
}
`

// mensajeDeleteViejo es el mensaje incorrecto del Delete (copiado del Put) que se corrige.
const mensajeDeleteViejo = `c.Data["message"] = "Error service Put: The request contains an incorrect data type or an invalid parameter"`
const mensajeDeleteNuevo = `c.Data["message"] = "Error service Delete: The request contains an incorrect data type or an invalid parameter"`

// erroresPersistenciaRaiz aplica la corrección a todos los controladores bajo raiz.
func erroresPersistenciaRaiz(raiz string, advertir func(string, ...interface{})) error {
	if err := depositarErrores(raiz); err != nil {
		return err
	}
	dir := filepath.Join(raiz, "controllers")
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
		if nombre == "errores.go" || nombre == "validacion.go" {
			continue
		}
		if err := corregirControlador(filepath.Join(dir, nombre), advertir); err != nil {
			return err
		}
	}
	return nil
}

// depositarErrores escribe controllers/errores.go si no existe.
func depositarErrores(raiz string) error {
	ruta := filepath.Join(raiz, "controllers", "errores.go")
	if _, err := os.Stat(ruta); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	return os.WriteFile(ruta, []byte(plantillaErrores), 0o644)
}

// insercion describe un punto donde insertar la llamada a abortarSiBaseNoDisponible.
type insercion struct {
	offset  int    // offset de byte tras la línea del logger
	metodo  string // nombre del servicio (POST, GetOne, ...)
	errVar  string // nombre de la variable de error usada en Error()
	sangria string // sangría de la línea del logger
}

// corregirControlador inserta la llamada tras cada beeLogger.Log.Error(err.Error()) en los
// métodos objetivo y corrige el mensaje del Delete.
func corregirControlador(ruta string, advertir func(string, ...interface{})) error {
	origen, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	if !esControladorEntidad(origen) {
		return nil
	}
	if bytes.Contains(origen, []byte("abortarSiBaseNoDisponible(")) {
		return nil // ya corregido
	}
	fset := token.NewFileSet()
	archivo, err := parser.ParseFile(fset, ruta, origen, parser.ParseComments)
	if err != nil {
		return err
	}

	var inserciones []insercion
	var edicionMensaje *edicion
	for _, decl := range archivo.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Body == nil || !metodosObjetivo[fn.Name.Name] {
			continue
		}
		if fn.Name.Name == "Delete" {
			ini := fset.Position(fn.Body.Lbrace).Offset
			fin := fset.Position(fn.Body.Rbrace).Offset
			if rel := bytes.Index(origen[ini:fin], []byte(mensajeDeleteViejo)); rel >= 0 {
				edicionMensaje = &edicion{
					offset:    ini + rel,
					longVieja: len(mensajeDeleteViejo),
					texto:     mensajeDeleteNuevo,
				}
			}
		}
		servicio := fn.Name.Name
		if servicio == "Post" {
			servicio = "POST"
		}
		// Recolecta los bloques de error cuyo error proviene de una llamada a models.*; solo
		// esos reciben la detección de base no disponible. Los errores de json.Unmarshal o de
		// strconv (id de la ruta) no son de persistencia y se dejan intactos.
		for _, stmt := range bloquesConError(fn.Body) {
			exprStmt := stmt.logger
			errVar := stmt.errVar
			finLinea := fset.Position(exprStmt.End()).Offset
			sangria := sangriaDe(origen, fset.Position(exprStmt.Pos()).Offset)
			inserciones = append(inserciones, insercion{
				offset:  finLinea,
				metodo:  servicio,
				errVar:  errVar,
				sangria: sangria,
			})
		}
	}

	// Reúne todas las ediciones (inserciones y corrección del mensaje) y las aplica de atrás
	// hacia adelante, para que cada offset siga siendo válido.
	var edes []edicion
	for _, ins := range inserciones {
		linea := "\n" + ins.sangria + "abortarSiBaseNoDisponible(&c.Controller, \"" + ins.metodo + "\", " + ins.errVar + ")"
		edes = append(edes, edicion{offset: ins.offset, longVieja: 0, texto: linea})
	}
	if edicionMensaje != nil {
		edes = append(edes, *edicionMensaje)
	}
	sort.Slice(edes, func(i, j int) bool { return edes[i].offset > edes[j].offset })

	resultado := origen
	for _, e := range edes {
		var buf bytes.Buffer
		buf.Write(resultado[:e.offset])
		buf.WriteString(e.texto)
		buf.Write(resultado[e.offset+e.longVieja:])
		resultado = buf.Bytes()
	}

	if bytes.Equal(resultado, origen) {
		return nil
	}
	formateado, err := format.Source(resultado)
	if err != nil {
		return fmt.Errorf("%s: no se pudo formatear: %w", ruta, err)
	}
	return os.WriteFile(ruta, formateado, 0o644)
}

// edicion es una sustitución de longVieja bytes por texto en el offset indicado. Una
// inserción pura tiene longVieja 0.
type edicion struct {
	offset    int
	longVieja int
	texto     string
}

// bloqueError asocia la sentencia del logger con la variable de error de su bloque.
type bloqueError struct {
	logger *ast.ExprStmt
	errVar string
}

// bloquesConError recorre el cuerpo de una función y retorna las sentencias
// beeLogger.Log.Error(<var>.Error()) cuyo <var> proviene de una llamada a models.*. Cubre
// los dos patrones de bee: el else de `if _, err := models.X(); err == nil { } else { }` y
// el cuerpo de `if err != nil` precedido por `v, err := models.X()`.
func bloquesConError(body *ast.BlockStmt) []bloqueError {
	var res []bloqueError
	var recorrer func(stmts []ast.Stmt)
	recorrer = func(stmts []ast.Stmt) {
		for i, stmt := range stmts {
			switch s := stmt.(type) {
			case *ast.IfStmt:
				// Error de models en el init: if _, err := models.X(); err == nil {...} else {...}
				if origenModels(s.Init) {
					if v := condErrVar(s.Cond); v != "" {
						// El manejo del error está en el else (la condición es err == nil).
						if s.Else != nil {
							if lg, ev := loggerEnBloque(s.Else); lg != nil && ev == v {
								res = append(res, bloqueError{logger: lg, errVar: ev})
							}
						}
						if lg, ev := loggerEnBloque(s.Body); lg != nil && ev == v && esErrNoNil(s.Cond) {
							res = append(res, bloqueError{logger: lg, errVar: ev})
						}
					}
				} else if esErrNoNil(s.Cond) {
					// if err != nil {...}: el error viene de una asignación previa con models.X
					v := condErrVar(s.Cond)
					if v != "" && asignadoDesdeModels(stmts[:i], v) {
						if lg, ev := loggerEnBloque(s.Body); lg != nil && ev == v {
							res = append(res, bloqueError{logger: lg, errVar: ev})
						}
					}
				}
				// Recurre en cuerpos anidados.
				recorrer(s.Body.List)
				if s.Else != nil {
					if b, ok := s.Else.(*ast.BlockStmt); ok {
						recorrer(b.List)
					}
				}
			case *ast.BlockStmt:
				recorrer(s.List)
			}
		}
	}
	recorrer(body.List)
	return res
}

// origenModels indica si el init de un if es una asignación cuyo RHS llama a models.*.
func origenModels(init ast.Stmt) bool {
	assign, ok := init.(*ast.AssignStmt)
	if !ok {
		return false
	}
	for _, rhs := range assign.Rhs {
		if llamaModels(rhs) {
			return true
		}
	}
	return false
}

// asignadoDesdeModels indica si var se asignó desde una llamada a models.* en las sentencias
// previas del mismo bloque.
func asignadoDesdeModels(previas []ast.Stmt, variable string) bool {
	for _, stmt := range previas {
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok {
			continue
		}
		asignaVar := false
		for _, lhs := range assign.Lhs {
			if id, ok := lhs.(*ast.Ident); ok && id.Name == variable {
				asignaVar = true
			}
		}
		if !asignaVar {
			continue
		}
		for _, rhs := range assign.Rhs {
			if llamaModels(rhs) {
				return true
			}
		}
	}
	return false
}

// llamaModels indica si la expresión es una llamada models.X(...).
func llamaModels(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "models"
}

// condErrVar retorna el nombre de la variable de error comparada en una condición
// err == nil o err != nil.
func condErrVar(cond ast.Expr) string {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok {
		return ""
	}
	if id, ok := bin.X.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// esErrNoNil indica si la condición es `<var> != nil`.
func esErrNoNil(cond ast.Expr) bool {
	bin, ok := cond.(*ast.BinaryExpr)
	return ok && bin.Op == token.NEQ
}

// loggerEnBloque busca, directamente en el bloque, la primera sentencia
// beeLogger.Log.Error(<var>.Error()) y retorna la sentencia y el nombre de <var>.
func loggerEnBloque(bloque ast.Stmt) (*ast.ExprStmt, string) {
	b, ok := bloque.(*ast.BlockStmt)
	if !ok {
		return nil, ""
	}
	for _, stmt := range b.List {
		exprStmt, ok := stmt.(*ast.ExprStmt)
		if !ok {
			continue
		}
		if v, ok := loggerErrorVar(exprStmt.X); ok {
			return exprStmt, v
		}
	}
	return nil, ""
}

// loggerErrorVar indica si la expresión es beeLogger.Log.Error(<var>.Error()) y retorna el
// nombre de <var>.
func loggerErrorVar(expr ast.Expr) (string, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return "", false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Error" {
		return "", false
	}
	// sel.X debe ser beeLogger.Log
	logSel, ok := sel.X.(*ast.SelectorExpr)
	if !ok || logSel.Sel.Name != "Log" {
		return "", false
	}
	if id, ok := logSel.X.(*ast.Ident); !ok || id.Name != "beeLogger" {
		return "", false
	}
	// El argumento debe ser <var>.Error()
	argCall, ok := call.Args[0].(*ast.CallExpr)
	if !ok {
		return "", false
	}
	argSel, ok := argCall.Fun.(*ast.SelectorExpr)
	if !ok || argSel.Sel.Name != "Error" {
		return "", false
	}
	id, ok := argSel.X.(*ast.Ident)
	if !ok {
		return "", false
	}
	return id.Name, true
}

// sangriaDe retorna los tabuladores o espacios al inicio de la línea que contiene offset.
func sangriaDe(datos []byte, offset int) string {
	inicio := offset
	for inicio > 0 && datos[inicio-1] != '\n' {
		inicio--
	}
	fin := inicio
	for fin < len(datos) && (datos[fin] == '\t' || datos[fin] == ' ') {
		fin++
	}
	return string(datos[inicio:fin])
}

// esControladorEntidad indica si el archivo declara un tipo <Entidad>Controller.
func esControladorEntidad(datos []byte) bool {
	return bytes.Contains(datos, []byte("Controller struct"))
}

func main() {
	raiz := flag.String("raiz", ".", "raíz del repositorio a corregir")
	flag.Parse()
	advertir := func(formato string, args ...interface{}) {
		fmt.Fprintf(os.Stderr, "ADVERTENCIA: "+formato+"\n", args...)
	}
	if err := erroresPersistenciaRaiz(*raiz, advertir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("Corrección de errores de persistencia completada")
}
