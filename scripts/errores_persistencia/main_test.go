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

// TestErroresPersistenciaReproduceNotificacion: aplicado al código original de notificacion,
// el script inserta las llamadas a abortarSiBaseNoDisponible, corrige el mensaje del Delete y
// deposita controllers/errores.go, igual que el commit de origen. Es el oráculo.
func TestErroresPersistenciaReproduceNotificacion(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	var r recolector
	if err := erroresPersistenciaRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if len(r.avisos) != 0 {
		t.Errorf("No se esperaban advertencias y se obtuvieron: %v", r.avisos)
	}
	for _, ruta := range []string{"controllers/notificacion.go", "controllers/errores.go"} {
		esperado := leerArchivo(t, filepath.Join(dirFixtures, "despues", ruta))
		obtenido := leerArchivo(t, filepath.Join(raiz, ruta))
		if !bytes.Equal(obtenido, esperado) {
			t.Errorf("%s no coincide con el oráculo.\n--- obtenido ---\n%s", ruta, obtenido)
		}
	}
}

// TestErroresPersistenciaEsIdempotente: una segunda ejecución no modifica ningún archivo.
func TestErroresPersistenciaEsIdempotente(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	if err := erroresPersistenciaRaiz(raiz, (&recolector{}).advertir); err != nil {
		t.Fatal("La primera ejecución falló:", err)
	}
	rutaCtl := filepath.Join(raiz, "controllers/notificacion.go")
	rutaErr := filepath.Join(raiz, "controllers/errores.go")
	primeraCtl := leerArchivo(t, rutaCtl)
	primeraErr := leerArchivo(t, rutaErr)

	var r recolector
	if err := erroresPersistenciaRaiz(raiz, r.advertir); err != nil {
		t.Fatal("La segunda ejecución falló:", err)
	}
	if !bytes.Equal(primeraCtl, leerArchivo(t, rutaCtl)) {
		t.Error("La segunda ejecución cambió controllers/notificacion.go")
	}
	if !bytes.Equal(primeraErr, leerArchivo(t, rutaErr)) {
		t.Error("La segunda ejecución cambió controllers/errores.go")
	}
	if len(r.avisos) != 0 {
		t.Errorf("La segunda ejecución no debía advertir y advirtió: %v", r.avisos)
	}
}

// TestErroresPersistenciaNoSobrescribeErrores: si controllers/errores.go ya existe, el
// script no lo reemplaza.
func TestErroresPersistenciaNoSobrescribeErrores(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	propio := []byte("package controllers\n\n// archivo propio del repositorio\n")
	if err := os.WriteFile(filepath.Join(raiz, "controllers", "errores.go"), propio, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := erroresPersistenciaRaiz(raiz, (&recolector{}).advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if !bytes.Equal(leerArchivo(t, filepath.Join(raiz, "controllers", "errores.go")), propio) {
		t.Error("El script sobrescribió controllers/errores.go existente")
	}
}
