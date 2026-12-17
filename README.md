[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1004 River Lab demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1004 logo">

# ARA 1004 — River Lab

**Dial the rain, watch the flume answer.** A local, private fluvial laboratory
bench that simulates river scenarios and experiments: channel flow, storm
response, flood risk and sediment transport — on your machine only.

## What it does

Give it a channel (width, depth, slope, Manning roughness), a catchment and a
rainfall experiment, and River Lab computes:

- **Flow** — Manning velocity and discharge, hydraulic radius, Froude number
  and flow regime (subcritical / critical / supercritical).
- **Storm response** — an SCS-style runoff peak and a 24 h gamma hydrograph.
- **Flood risk** — peak depth (Manning inverted by bisection) versus bankfull
  depth: low, moderate, high or overtopping.
- **Sediment** — bed shear stress, Shields parameter and Meyer-Peter & Müller
  bedload capacity.

The web bench shows a simulation flume with rainfall and depth sliders,
scenario presets (dry / light rain / storm / extreme storm), big result
numbers and the hydrograph response curve. The interface is trilingual —
English (default), Portuguese and Spanish, with a visible selector and the
preference saved in your browser.

## Real example (deterministic demo)

Fictional Violet Creek, four rainfall experiments on the same river:

```
$ ./bin/ara1004 demo
River Lab — rainfall experiments on Violet Creek (fictional)

scenario          rain mm  base Q m3/s  peak Q m3/s     peak depth m  flood risk
dry                     0        29.69        29.69             1.80  moderate
light rain             15        29.69        33.94             1.97  moderate
storm                  45        29.69        42.42             2.28  high
extreme storm         110        29.69        60.80             2.92  overtopping

velocity m/s: 1.38 | regime: subcritical (Fr 0.33) | bedload kg/s: 0.784
```

`demo` also accepts `--lang pt` and `--lang es`.

![River Lab web bench](assets/print.png)

![Demo hydrographs](assets/grafico.svg)

## How to run

Requires Go 1.22+ (standard library only, zero dependencies).

```sh
./bin/ara1004 demo                                   # offline demo
./bin/ara1004 simulate exemplo/river-example.json    # your river, JSON in/out
./bin/ara1004 serve                                  # web bench
./bin/ara1004 grafico assets/grafico.svg             # regenerate the chart
./bin/ara1004 --version
make check                                           # vet + tests + chart diff
```

Open <http://127.0.0.1:10040> after `serve`.

## API (local only, 127.0.0.1:10040)

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1004","porta":10040}` |
| `GET /api/demo` | demo input, result and the four scenarios |
| `POST /api/simulate` | body like `exemplo/river-example.json`, returns the full result with hydrograph |

## Model and honest limits

Textbook formulas, documented in `river.go`: Manning (SI), Froude, bed shear
`tau = rho·g·R·S`, Meyer-Peter & Müller bedload, SCS metric runoff peak
`Qp = 0.208·A·excess/tp`, gamma hydrograph shape. Assumptions: rectangular
channel, steady uniform flow, no tributaries, no infiltration dynamics, no
calibration against observations.

**This is a simplified educational model. It does not replace official
agencies, flood warnings or a hydrological study.** Do not use it for safety,
engineering or land-use decisions.

## Privacy

Local and private by design: the server binds only to `127.0.0.1`, there is no
telemetry, no CDN and no external network call. Your scenarios never leave
your machine.

## Tests

```sh
make test    # go vet + go test ./...
make check   # tests + deterministic grafico diff + demo + simulate example
```

Tests cover the Manning core against hand-computed values, depth inversion,
sediment threshold, validation, the API, and the trilingual contract
(equivalent EN/PT/ES dictionary keys, language selector, three linked READMEs).

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
