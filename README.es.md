[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demostración del ARA 1004 Laboratorio de Ríos](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo del ARA 1004">

# ARA 1004 — Laboratorio de Ríos

**Ajusta la lluvia y observa cómo responde el canal.** Una mesa de laboratorio
fluvial local y privada que simula escenarios y experimentos de ríos: flujo en
el cauce, respuesta a tormentas, riesgo de crecida y transporte de sedimentos,
solo en tu máquina.

## Qué hace

Indica un cauce (ancho, profundidad, pendiente, rugosidad de Manning), una
cuenca y un experimento de lluvia, y el Laboratorio de Ríos calcula:

- **Flujo** — velocidad y caudal de Manning, radio hidráulico, número de
  Froude y régimen (subcrítico / crítico / supercrítico).
- **Respuesta a la tormenta** — pico de escorrentía estilo SCS e hidrograma
  gamma de 24 h.
- **Riesgo de crecida** — profundidad pico (Manning invertido por bisección)
  frente a la profundidad de cauce lleno: bajo, moderado, alto o desbordando.
- **Sedimentos** — tensión de corte en el fondo, parámetro de Shields y
  capacidad de carga de fondo de Meyer-Peter & Müller.

La mesa web muestra un canal de simulación con controles de lluvia y
profundidad, escenarios listos (seco / lluvia ligera / tormenta / tormenta
extrema), números grandes de resultado y la curva de respuesta del
hidrograma. La interfaz es trilingüe: inglés (predeterminado), portugués y
español, con selector visible y preferencia guardada en el navegador.

## Ejemplo real (demo determinista)

Arroyo Violeta ficticio, cuatro experimentos de lluvia en el mismo río:

```
$ ./bin/ara1004 demo --lang es
Laboratorio de Ríos — experimentos de lluvia en el Arroyo Violeta (ficticio)
...
extreme storm         110        29.69        60.80             2.92  overtopping
```

La salida completa en inglés está en el [README.md](README.md); `demo` acepta
`--lang en`, `--lang pt` y `--lang es`.

![Mesa web del Laboratorio de Ríos](assets/print.png)

![Hidrogramas de la demo](assets/grafico.svg)

## Cómo ejecutar

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias).

```sh
./bin/ara1004 demo                                   # demo sin conexión
./bin/ara1004 simulate exemplo/river-example.json    # tu río, JSON de entrada/salida
./bin/ara1004 serve                                  # mesa web
./bin/ara1004 grafico assets/grafico.svg             # regenera el gráfico
./bin/ara1004 --version
make check                                           # vet + pruebas + diff del gráfico
```

Abre <http://127.0.0.1:10040> después de `serve`.

## API (solo local, 127.0.0.1:10040)

| Ruta | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1004","porta":10040}` |
| `GET /api/demo` | entrada de la demo, resultado y los cuatro escenarios |
| `POST /api/simulate` | cuerpo como `exemplo/river-example.json`, devuelve el resultado completo con hidrograma |

## Modelo y límites honestos

Fórmulas clásicas, documentadas en `river.go`: Manning (SI), Froude, tensión
en el fondo `tau = rho·g·R·S`, carga de fondo de Meyer-Peter & Müller, pico de
escorrentía SCS métrico `Qp = 0.208·A·exceso/tp`, hidrograma gamma. Supuestos:
cauce rectangular, flujo uniforme permanente, sin afluentes, sin dinámica de
infiltración, sin calibración con observaciones.

**Es un modelo educativo simplificado. No sustituye a organismos oficiales,
alertas de crecida ni a un estudio hidrológico.** No lo uses para decisiones
de seguridad, ingeniería o uso del suelo.

## Privacidad

Local y privado por diseño: el servidor escucha solo en `127.0.0.1`, sin
telemetría, sin CDN y sin ninguna llamada de red externa. Tus escenarios nunca
salen de tu máquina.

## Pruebas

```sh
make test    # go vet + go test ./...
make check   # pruebas + diff determinista del gráfico + demo + ejemplo
```

Las pruebas cubren el núcleo de Manning contra valores calculados a mano, la
inversión de profundidad, el umbral de sedimentos, la validación, la API y el
contrato trilingüe (claves equivalentes EN/PT/ES, selector de idioma, tres
README enlazados).

## Licencia

MIT — Copyright (c) 2026 allyxzs. Consulta [LICENSE](LICENSE).
