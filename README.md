# ARA 890 · Origami & Papercraft

![Demonstração: a folha quadrada se dobrando etapa a etapa até virar um tsuru](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 890: tsuru de papel sobre folhas coloridas">

**Uma folha quadrada e as duas mãos.**

O ARA 890 é o agente de dobraduras da família ARA: catálogo de modelos
de origami com os passos de dobra, diagrama passo a passo em SVG,
estimativa de tempo conforme a sua prática, tamanho da peça pronta a
partir do papel e planificação papercraft de caixa aberta com abas de
colagem — tudo local e privado, em Go só com a biblioteca padrão, sem
mandar nada para a nuvem.

## O que ele faz

- **Catálogo da mesa**: avião dardo, barco, caixa masu, sapo saltador,
  lírio e tsuru, cada um com dificuldade (1 a 5), descrição e os passos
  de dobra escritos em português, do vinco à peça pronta.
- **Diagrama de dobras em SVG**: um painel por passo, com a folha
  colorida, a linha de dobra tracejada em vermelho e seta verde para os
  movimentos de abrir e virar — pronto para imprimir e seguir.
- **Planejamento do projeto**: dado modelo, papel, experiência e
  quantidade, estima o tempo por peça e no total (a mão iniciante leva
  1,7× o tempo da intermediária; a avançada, 0,6×), o tamanho final da
  peça e a área de papel. Avisa se o papel é pequeno demais para o
  modelo — e lembra da lenda quando o projeto chega a mil tsurus.
- **Planificação papercraft**: caixa aberta de qualquer medida, com
  base, quatro paredes e abas de colagem posicionadas em centímetros,
  folha a recortar, área líquida e conferência de caber numa A4, com
  SVG para recortar no contorno e dobrar no tracejado.
- **Mesa de dobrar web**: tampo de madeira, folhas coloridas espalhadas
  e um tsuru no centro; escolha o modelo e a fileira de painéis do
  diagrama se monta embaixo, com a etiqueta do plano ao lado.

## Demo

A demonstração é determinística e offline: planeja dez tsurus fictícios
em papel de 15 cm na mão iniciante (o mesmo projeto de
[`exemplo/projeto-demo.json`](exemplo/projeto-demo.json)) e resume o
catálogo.

```console
$ ./bin/ara890 demo
ARA 890 · Origami & Papercraft — demo determinística
Tsuru (grua) — papel de 15 cm, mão iniciante, 10 peça(s)
Dificuldade 4 de 5 · 7 dobras por peça · peça pronta com ~14.3 cm
Tempo: ~40.5 min por peça · ~405.0 min no total · papel: 2250 cm²
Passos:
  1. Base preliminar — Dobre as diagonais e colapse na base preliminar, abertura para baixo.
  2. Dobra pétala (frente) — Bordas ao centro, ponta para baixo, desdobre e levante a ponta abrindo a pétala.
  3. Dobra pétala (verso) — Vire e repita a dobra pétala: nasce a base do pássaro.
  4. Afinar as pernas — Leve as bordas inferiores ao centro nos dois lados, afinando as duas pontas.
  5. Pescoço e cauda — Suba as pontas finas em dobra reversa interna, uma para cada lado.
  6. A cabeça — Na ponta do pescoço, faça uma dobra reversa pequena: o bico.
  7. As asas — Dobre as asas para baixo dos dois lados e abra o corpo soprando por baixo.
Catálogo da mesa:
  aviao      Avião dardo      dificuldade 1 · 6 dobras · ~10 min na mão intermediária
  barco      Barco de papel   dificuldade 2 · 7 dobras · ~16 min na mão intermediária
  caixa-masu Caixa masu       dificuldade 2 · 6 dobras · ~14 min na mão intermediária
  sapo       Sapo saltador    dificuldade 3 · 6 dobras · ~17 min na mão intermediária
  lirio      Lírio            dificuldade 4 · 6 dobras · ~20 min na mão intermediária
  tsuru      Tsuru (grua)     dificuldade 4 · 7 dobras · ~24 min na mão intermediária
```

![Print da mesa de dobrar com folhas coloridas, o tsuru e a etiqueta do plano](assets/print.png)

![Gráfico do tempo estimado por modelo na mão iniciante, gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ — nenhuma dependência externa.

```bash
./bin/ara890 demo                              # a demo acima
./bin/ara890 planejar exemplo/projeto-demo.json
./bin/ara890 modelos                           # catálogo da mesa
./bin/ara890 diagrama tsuru diagrama.svg       # diagrama imprimível
./bin/ara890 caixa 8 6 4 --svg caixa.svg       # planificação da caixa
./bin/ara890 grafico assets/grafico.svg        # gráfico de tempos
./bin/ara890 serve                             # mesa em http://127.0.0.1:8900
./bin/ara890 --version
```

Ou pelos atalhos do `Makefile`: `make demo`, `make serve`, `make test`,
`make check`.

### Formato do projeto

```json
{"modelo": "tsuru", "papelCm": 15, "experiencia": "iniciante", "quantidade": 10}
```

`experiencia` aceita `iniciante`, `intermediario` ou `avancado`.

## API local

O servidor escuta **só em 127.0.0.1:8900**, sem log de acesso:

| Rota | O que devolve |
| --- | --- |
| `GET /` | a mesa de dobrar (página) |
| `GET /api/health` | `{"ok":true,"agente":"ara890","porta":8900,…}` |
| `GET /api/demo` | plano da demo + resumo do catálogo |
| `POST /api/planejar` | projeto em JSON → plano com passos |
| `POST /api/caixa` | medidas em JSON → planificação + SVG |

## Testes

```bash
make test    # go vet + go test — 15 testes
make check   # testes + gráfico byte a byte + demo + projeto/diagrama/caixa
```

Os testes cobrem o catálogo e seus passos, a escala de tempo por
experiência e dificuldade, o tamanho final, avisos do planejamento,
validação de entradas, o diagrama SVG, a planificação da caixa (folha,
área, A4), a demo e o gráfico determinísticos e as rotas da API.

## Privacidade

Local e privado por desenho: o servidor só escuta em `127.0.0.1`, não
há telemetria, CDN nem rede externa, e os seus projetos nunca saem da
sua máquina.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
