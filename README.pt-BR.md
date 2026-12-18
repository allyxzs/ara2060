# ARA 2060 — Laboratório de Futuros da Comida

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="logo"> **Prateleiras de fazenda vertical para a comida de amanhã.**

## O que faz

Compare sistemas de cultivo do futuro da comida como prateleiras iluminadas — torres de folhas, prateleiras de tomate, porões de cogumelos, racks de proteína de feijão, paredes de algas. Para cada sistema calcula colheita anual (área × camadas × rendimento), proteína e quantas pessoas cobre na necessidade anual (50 g/dia), pegadas de água e energia, terra economizada frente ao campo (3 kg/m²·ano), nota de futuro 0–100, nível e movimentos concretos do laboratório. Ranking, demo determinística, gráfico gerado pelo próprio código, CLI e API local — tudo offline, só biblioteca padrão do Go.

![print](assets/print.png)

![chart](assets/grafico.svg)

## Demo determinística

Fictional fixed data, reference date 2026-12-18, fully offline:

```text
ARA 2060 — Food Futures Lab (demo, 2026-12-18)
- Mushroom Cellar      score  64.8 promising  harvest    12960 kg protein   401.8 kg (22.0 people) water  233.3 m3 energy   36.3 MWh -> [nutrient_loop]
- Bean Protein Rack    score  63.7 promising  harvest    10500 kg protein  2205.0 kg (120.8 people) water  577.5 m3 energy   37.8 MWh -> [recycle_water nutrient_loop]
- Leafy Greens Tower   score  62.4 promising  harvest    30720 kg protein   675.8 kg (37.0 people) water  368.6 m3 energy  199.7 MWh -> [cut_energy led_schedule add_protein_crop nutrient_loop]
- Tomato Shelf         score  61.8 promising  harvest    22400 kg protein   201.6 kg (11.0 people) water  784.0 m3 energy   94.1 MWh -> [recycle_water add_protein_crop expand_layers nutrient_loop]
- Algae Panel Wall     score  61.3 promising  harvest     3240 kg protein  1360.8 kg (74.6 people) water   25.9 m3 energy   24.3 MWh -> [cut_energy led_schedule expand_layers nutrient_loop]
5 systems · mean score 62.8 · best Mushroom Cellar · total 79820 kg · protein 4845.0 kg
```

## Como rodar

```sh
make demo        # deterministic demo
./bin/ara2060 lab exemplo/sistemas.json
make serve       # http://127.0.0.1:20600
make check       # tests + chart diff + demo + example
```

CLI accepts `--lang en|pt|es` and `--version`.

## API local

`GET /api/health` → `{"ok":true,"agente":"ara2060","porta":20600}` · `GET /api/demo` → JSON da demo · `POST /api/lab` com seu JSON → JSON da análise. A interface web é trilíngue (EN padrão, PT, ES) com seletor visível salvo em localStorage.

## Testes

`make check` roda toda a suíte de testes (incluindo cobertura trilíngue de UI/READMEs), regenera o gráfico e compara byte a byte, e executa a demo e o comando principal no exemplo incluído.

## Privacidade

Roda só em `127.0.0.1:20600`. Sem rede externa, sem CDN, sem telemetria, sem conta. Seus cenários nunca saem da sua máquina. Só biblioteca padrão, zero dependências.

## Limites honestos

Laboratório local de planejamento com fatores simplificados. Não substitui agrônomos, regras de segurança alimentar nem profissionais de nutrição; rendimentos e consumo de energia variam muito por cultura, clima e equipamento.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
