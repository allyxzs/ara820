<p align="center">
  <img src="assets/logo.svg" width="96" alt="Logo do ARA 820 · Arquitetura Conceitual: volumes brancos de maquete sobre base de corte, com rosa dos ventos">
</p>

# ARA 820 · Arquitetura Conceitual

> **Da maquete de papelão ao memorial: o conceito da casa antes do projeto.**

![Demonstração do ARA 820 · Arquitetura Conceitual: o sol girando de leste a oeste sobre os volumes brancos da maquete, com as sombras acompanhando](assets/demo.gif)

`Go (só stdlib)` · `100% local e privado` · `127.0.0.1:8200` · `sem dependências` · `MIT`

Agente de **conceitos de espaços, plantas e renders** que roda inteiro na
sua máquina: você diz quantos quartos e o tamanho do terreno e ele monta o
**programa de necessidades**, desenha a **planta baixa esquemática** em SVG
(retângulos proporcionais às áreas, portas, janelas no lado da orientação,
norte e escala gráfica), calcula **áreas e índices** (útil, construída,
aproveitamento, iluminação natural), avalia a **insolação** de cada ambiente
pela orientação da janela e escreve o **memorial conceitual** em Markdown.
Tudo determinístico e offline — sem conta, nuvem, telemetria, CDN ou fonte
externa. É estudo de conceito: **não substitui projeto de arquiteto(a)** nem
aprovação municipal.

![Print do ateliê de maquetes do ARA 820: volumes brancos proporcionais às áreas sobre a base de corte, arco do sol L–N–O e cartão de índices](assets/print.png)

![Planta baixa esquemática da demonstração gerada pelo próprio código Go: 11 ambientes proporcionais, janelas azuis, portas em arco, norte e escala](assets/grafico.svg)

## O que ele faz

### 1. Programa de necessidades

Casa térrea conceitual gerada a partir do número de quartos (1–6) e da
suíte: sala de estar/jantar, cozinha, lavanderia, banheiros, quartos,
escritório/estudo, varanda e circulação — cada ambiente com área útil,
tipo (social, íntimo, serviço, circulação), área e orientação da janela e
horas de permanência. Sala e cozinha crescem com o número de quartos.

### 2. Planta baixa esquemática (SVG)

Os ambientes viram retângulos de **área proporcional** (proporção alvo
1,4:1) distribuídos em faixas dentro da largura do lote — setor social na
frente, íntimo no fundo. O desenho traz malha de 1 m, **janela** como traço
azul na parede da orientação, **porta** em arco, nome e área de cada
ambiente, **norte** e **escala gráfica** de 5 m. Sai pela CLI
(`planta --saida planta.svg`), pela API (`/api/planta.svg`) e é o
`assets/grafico.svg` deste repositório (gerado pelo próprio código).

### 3. Áreas, índices e insolação

- **Área construída estimada** = área útil + 12% (paredes).
- **Aproveitamento** = área construída ÷ área do terreno.
- **Iluminação natural** por ambiente = área da janela ÷ área do piso
  (referência usual ≥ 12,5%, ou 1/8) e média do conjunto.
- **Insolação simplificada** para latitude ~-23°: horas de sol direto por
  orientação (N 6,5 h · NE/NO 5,5 h · L 4,5 h · O 4,0 h · S 1,5 h…), nota
  por ambiente com bônus para manhã/norte e penalidade para o sol da tarde
  do oeste, e **nota geral ponderada** pelas horas de permanência.

### 4. Memorial conceitual

Markdown pronto para guardar ou compartilhar: resumo do estudo, tabela do
programa (área, janela, iluminação, sol, avaliação), índices e diretrizes.
Veja o exemplo gerado em
[`exemplo/memorial-casa-3-quartos.md`](exemplo/memorial-casa-3-quartos.md).

## Demonstração (valores conferidos)

`./bin/ara820 demo` é fixa, offline e determinística — casa de 3 quartos
com suíte em terreno 12×25 m (300 m²):

```text
Programa de necessidades (11 ambientes):
  Sala de estar/jantar     28,0 m² · social     · janela L (4,8 m², iluminação 17,1%) · sol 4,5 h · boa (7,4)
  Cozinha                  11,4 m² · servico    · janela S (1,8 m², iluminação 15,8%) · sol 1,5 h · fraca (0,8)
  Suíte principal          15,5 m² · intimo     · janela L (2,4 m², iluminação 15,5%) · sol 4,5 h · boa (7,4)
  Quarto 2                 11,0 m² · intimo     · janela N (2,4 m², iluminação 21,8%) · sol 6,5 h · ótima (9,8)
  Escritório/estudo         8,5 m² · intimo     · janela NE (2,0 m², iluminação 23,5%) · sol 5,5 h · ótima (8,6)
  … (mais 6 ambientes)

Área útil 114,3 m² · construída estimada 128,0 m² (+12% paredes) · aproveitamento 42,7% do terreno
Iluminação média 21,6% · nota de insolação 7,4 de 10 · implantação esquemática 11,3 × 13,5 m
```

## Como rodar

Pré-requisito: Go 1.22+. Nenhuma dependência é baixada.

```sh
./bin/ara820 demo                                   # demonstração fixa
./bin/ara820 programa --quartos 4 --terreno 360     # programa + índices + insolação
./bin/ara820 planta --quartos 3 --saida planta.svg  # planta esquemática em SVG
./bin/ara820 memorial --saida memorial.md           # memorial conceitual
./bin/ara820 grafico assets/grafico.svg             # regenera o gráfico (byte a byte)
./bin/ara820 serve                                  # ateliê de maquetes web
./bin/ara820 --help
```

Opções comuns: `--quartos N`, `--sem-suite`, `--terreno M2`, `--largura M`
(largura do lote), `--saida caminho`. Também há
`make build|test|demo|programa|planta|memorial|grafico|serve|assets|check|clean`.

## Interface web — o ateliê de maquetes

`./bin/ara820 serve` sobe o **ateliê de maquetes** em
<http://127.0.0.1:8200/> (só localhost): base de corte verde quadriculada,
prancha com a **planta interativa** (redesenha ao mudar quartos, suíte,
terreno e largura do lote), volumes brancos de papelão proporcionais às
áreas, cartão de papelão com insolação/iluminação por ambiente e o memorial
em Markdown gerado na hora. HTML/CSS/JS inline, sem CDN e sem fonte externa.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara820","nome":"Arquitetura Conceitual"}` |
| `GET /api/demo` | texto da demonstração + estudo completo |
| `GET /api/estudo?quartos=3&suites=1&terreno=300&largura=12` | ambientes (com posição na planta), índices, `planta_svg` e `memorial` |
| `GET /api/planta.svg?quartos=4` | planta esquemática em SVG |
| `GET /api/memorial?quartos=4` | memorial conceitual em Markdown |

## Testes

```sh
go test ./... -count=1    # ou: make test (com go vet)
make check                # testes + gráfico regenerado e conferido byte a byte
```

12 testes cobrem o programa (demo e escala por quartos), os índices
conferidos, retângulos proporcionais dentro do lote, planta/gráfico SVG
determinísticos, insolação por orientação, iluminação, memorial, demo com
os valores-chave e o servidor (health, página e rotas do domínio).

## Privacidade

100% local e privado: o servidor escuta só em `127.0.0.1:8200`, nada é
enviado para a rede e não há contas, telemetria nem dependências externas —
só a stdlib do Go. Seus estudos ficam na sua máquina.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
