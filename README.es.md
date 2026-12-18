# ARA 2060 — Laboratorio de Futuros de la Comida

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="logo"> **Estanterías de granja vertical para la comida de mañana.**

## Qué hace

Compara sistemas de cultivo del futuro de la comida como estanterías iluminadas: torres de hojas, estanterías de tomate, sótanos de hongos, racks de proteína de frijol, muros de algas. Para cada sistema calcula cosecha anual (área × capas × rendimiento), proteína y a cuántas personas cubre su necesidad anual (50 g/día), huellas de agua y energía, tierra ahorrada frente al campo (3 kg/m²·año), nota de futuro 0–100, nivel y movimientos concretos del laboratorio. Ranking, demo determinista, gráfico generado por el propio código, CLI y API local — todo sin conexión, solo biblioteca estándar de Go.

![print](assets/print.png)

![chart](assets/grafico.svg)

## Demo determinista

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

## Cómo ejecutarlo

```sh
make demo        # deterministic demo
./bin/ara2060 lab exemplo/sistemas.json
make serve       # http://127.0.0.1:20600
make check       # tests + chart diff + demo + example
```

CLI accepts `--lang en|pt|es` and `--version`.

## API local

`GET /api/health` → `{"ok":true,"agente":"ara2060","porta":20600}` · `GET /api/demo` → JSON de la demo · `POST /api/lab` con tu JSON → JSON del análisis. La interfaz web es trilingüe (EN por defecto, PT, ES) con selector visible guardado en localStorage.

## Pruebas

`make check` ejecuta toda la suite de pruebas (incluida la cobertura trilingüe de UI/READMEs), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el comando principal con el ejemplo incluido.

## Privacidad

Se ejecuta solo en `127.0.0.1:20600`. Sin red externa, sin CDN, sin telemetría, sin cuenta. Tus escenarios nunca salen de tu máquina. Solo biblioteca estándar, cero dependencias.

## Límites honestos

Laboratorio local de planificación con factores simplificados. No sustituye a agrónomos, normas de seguridad alimentaria ni profesionales de nutrición; rendimientos y consumo energético varían mucho según cultivo, clima y equipo.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
