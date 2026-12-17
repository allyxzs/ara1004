[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demonstração do ARA 1004 Laboratório de Rios](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 1004">

# ARA 1004 — Laboratório de Rios

**Ajuste a chuva e veja a calha responder.** Uma bancada de laboratório fluvial
local e privada que simula cenários e experimentos de rios: escoamento no
canal, resposta a tempestades, risco de cheia e transporte de sedimentos —
só na sua máquina.

## O que faz

Informe um canal (largura, profundidade, declividade, rugosidade de Manning),
uma bacia e um experimento de chuva, e o Laboratório de Rios calcula:

- **Escoamento** — velocidade e vazão de Manning, raio hidráulico, número de
  Froude e regime (subcrítico / crítico / supercrítico).
- **Resposta à tempestade** — pico de escoamento estilo SCS e hidrograma gama
  de 24 h.
- **Risco de cheia** — profundidade de pico (Manning invertido por bisseção)
  versus profundidade de margens plenas: baixo, moderado, alto ou transbordando.
- **Sedimentos** — tensão de cisalhamento no fundo, parâmetro de Shields e
  capacidade de carga de fundo de Meyer-Peter & Müller.

A bancada web mostra uma calha de simulação com controles de chuva e
profundidade, cenários prontos (seco / chuva leve / tempestade / tempestade
extrema), números grandes de resultado e a curva de resposta do hidrograma.
A interface é trilíngue — inglês (padrão), português e espanhol, com seletor
visível e preferência salva no navegador.

## Exemplo real (demo determinística)

Córrego Violeta fictício, quatro experimentos de chuva no mesmo rio:

```
$ ./bin/ara1004 demo --lang pt
Laboratório de Rios — experimentos de chuva no Córrego Violeta (fictício)
...
extreme storm         110        29.69        60.80             2.92  overtopping
```

A saída completa em inglês está no [README.md](README.md); `demo` aceita
`--lang en`, `--lang pt` e `--lang es`.

![Bancada web do Laboratório de Rios](assets/print.png)

![Hidrogramas da demo](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara1004 demo                                   # demo offline
./bin/ara1004 simulate exemplo/river-example.json    # seu rio, JSON de entrada/saída
./bin/ara1004 serve                                  # bancada web
./bin/ara1004 grafico assets/grafico.svg             # regenera o gráfico
./bin/ara1004 --version
make check                                           # vet + testes + diff do gráfico
```

Abra <http://127.0.0.1:10040> depois do `serve`.

## API (só local, 127.0.0.1:10040)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1004","porta":10040}` |
| `GET /api/demo` | entrada da demo, resultado e os quatro cenários |
| `POST /api/simulate` | corpo como `exemplo/river-example.json`, devolve o resultado completo com hidrograma |

## Modelo e limites honestos

Fórmulas clássicas, documentadas em `river.go`: Manning (SI), Froude, tensão
no fundo `tau = rho·g·R·S`, carga de fundo de Meyer-Peter & Müller, pico de
escoamento SCS métrico `Qp = 0.208·A·excesso/tp`, hidrograma gama. Premissas:
canal retangular, escoamento uniforme permanente, sem afluentes, sem dinâmica
de infiltração, sem calibração com observações.

**É um modelo educacional simplificado. Não substitui órgãos oficiais,
alertas de cheia nem estudo hidrológico.** Não use para decisões de segurança,
engenharia ou uso do solo.

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1`, sem
telemetria, sem CDN e sem nenhuma chamada de rede externa. Seus cenários nunca
saem da sua máquina.

## Testes

```sh
make test    # go vet + go test ./...
make check   # testes + diff determinístico do gráfico + demo + exemplo
```

Os testes cobrem o núcleo de Manning contra valores calculados à mão, a
inversão de profundidade, o limiar de sedimentos, a validação, a API e o
contrato trilíngue (chaves equivalentes EN/PT/ES, seletor de idioma, três
READMEs linkados).

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
