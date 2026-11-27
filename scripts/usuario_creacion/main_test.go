package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

const dirFixtures = "testdata"

// copiarArbol copia el árbol src dentro de dst.
func copiarArbol(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, ruta)
		b, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		destino := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return err
		}
		return os.WriteFile(destino, b, 0o644)
	})
	if err != nil {
		t.Fatal("No se pudo copiar el fixture:", err)
	}
}

type recolector struct{ avisos []string }

func (r *recolector) advertir(formato string, args ...interface{}) {
	r.avisos = append(r.avisos, fmt.Sprintf(formato, args...))
}

func leerArchivo(t *testing.T, ruta string) []byte {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal("No se pudo leer:", err)
	}
	return b
}

// TestUsuarioCreacionReproduceNotificacion: aplicado al código original de notificacion,
// el script agrega el campo UsuarioCreacionId al modelo, el rechazo 400 en el Post y la
// conservación del valor en el Put. Es el oráculo.
func TestUsuarioCreacionReproduceNotificacion(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	var r recolector
	if err := usuarioCreacionRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if len(r.avisos) != 0 {
		t.Errorf("No se esperaban advertencias y se obtuvieron: %v", r.avisos)
	}
	for _, ruta := range []string{"models/notificacion.go", "controllers/notificacion.go"} {
		esperado := leerArchivo(t, filepath.Join(dirFixtures, "despues", ruta))
		obtenido := leerArchivo(t, filepath.Join(raiz, ruta))
		if !bytes.Equal(obtenido, esperado) {
			t.Errorf("%s no coincide con el oráculo.\n--- obtenido ---\n%s", ruta, obtenido)
		}
	}
}

// TestUsuarioCreacionEsIdempotente: una segunda ejecución no modifica ningún archivo.
func TestUsuarioCreacionEsIdempotente(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	if err := usuarioCreacionRaiz(raiz, (&recolector{}).advertir); err != nil {
		t.Fatal("La primera ejecución falló:", err)
	}
	rutaMod := filepath.Join(raiz, "models/notificacion.go")
	rutaCtl := filepath.Join(raiz, "controllers/notificacion.go")
	primeraMod := leerArchivo(t, rutaMod)
	primeraCtl := leerArchivo(t, rutaCtl)

	var r recolector
	if err := usuarioCreacionRaiz(raiz, r.advertir); err != nil {
		t.Fatal("La segunda ejecución falló:", err)
	}
	if !bytes.Equal(primeraMod, leerArchivo(t, rutaMod)) {
		t.Error("La segunda ejecución cambió models/notificacion.go")
	}
	if !bytes.Equal(primeraCtl, leerArchivo(t, rutaCtl)) {
		t.Error("La segunda ejecución cambió controllers/notificacion.go")
	}
	if len(r.avisos) != 0 {
		t.Errorf("La segunda ejecución no debía advertir y advirtió: %v", r.avisos)
	}
}

// TestUsuarioCreacionOmiteSinColumna: una entidad cuya tabla no tiene usuario_creacion_id no
// se modifica.
func TestUsuarioCreacionOmiteSinColumna(t *testing.T) {
	raiz := t.TempDir()
	if err := os.MkdirAll(filepath.Join(raiz, "models"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(raiz, "controllers"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(raiz, "database"), 0o755); err != nil {
		t.Fatal(err)
	}
	sql := "CREATE TABLE \"x\".\"otro\" (\n  \"id\" serial PRIMARY KEY,\n  \"nombre\" text NOT NULL,\n  \"activo\" boolean NOT NULL\n);\n"
	if err := os.WriteFile(filepath.Join(raiz, "database", "agora_proveedores.sql"), []byte(sql), 0o644); err != nil {
		t.Fatal(err)
	}
	modelo := "package models\n\nimport \"time\"\n\ntype Otro struct {\n\tId            int       `orm:\"column(id);pk;auto\"`\n\tNombre        string    `orm:\"column(nombre)\"`\n\tActivo        bool      `orm:\"column(activo)\"`\n\tFechaCreacion time.Time `orm:\"column(fecha_creacion)\"`\n}\n\nfunc (t *Otro) TableName() string { return \"otro\" }\n"
	ctl := "package controllers\n\ntype OtroController struct{}\n\nfunc (c *OtroController) Post() {}\n"
	if err := os.WriteFile(filepath.Join(raiz, "models", "otro.go"), []byte(modelo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "controllers", "otro.go"), []byte(ctl), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := usuarioCreacionRaiz(raiz, (&recolector{}).advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if bytes.Contains(leerArchivo(t, filepath.Join(raiz, "models", "otro.go")), []byte("UsuarioCreacionId")) {
		t.Error("El script agregó UsuarioCreacionId a una entidad sin la columna")
	}
}
