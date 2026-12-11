CREATE TABLE "cotizaciones"."notificacion" (
  "id" serial PRIMARY KEY,
  "proveedor_notificado_id" integer NOT NULL,
  "tercero_notifica_id" integer NOT NULL,
  "estado_envio_id" integer NOT NULL,
  "activo" boolean NOT NULL DEFAULT (true),
  "fecha_creacion" timestamp NOT NULL DEFAULT (now()),
  "usuario_creacion_id" integer,
  "fecha_modificacion" timestamp,
  "usuario_modificacion_id" integer
);

