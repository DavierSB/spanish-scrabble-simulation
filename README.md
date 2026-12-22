# Simulación de partidas

¿Qué palabras aparecen de verdad en una partida de Scrabble en español? Este repositorio lo mide haciendo jugar a un bot contra sí mismo cientos de miles de veces y contando cada palabra que llega al tablero. De aquí sale el orden por importancia de las palabras en [Poliléxico](https://github.com/DavierSB/Polilexico).

## Resultado principal

En un millón de partidas (50 minutos, 8 hilos) aparecieron 320.260 palabras distintas de las 639.293 del léxico FILE2017: la mitad del diccionario no salió ni una vez.

| Palabras más frecuentes | % de las apariciones | % de los puntos* |
| ---: | ---: | ---: |
| 100 | 36,8 | 6,5 |
| 1.000 | 50,9 | 15,7 |
| 10.000 | 69,0 | 37,6 |
| 50.000 | 84,9 | 69,8 |
| 100.000 | 93,2 | 88,4 |

\* Con las palabras ordenadas por puntos, no por apariciones.

También se midió cuánto vale conocer una parte del vocabulario. Un jugador que elige como HastyBot, pero solo conoce ciertas familias de palabras, se enfrenta al HastyBot completo:

| Familias elegidas por puntos | Palabras | Puntos por partida | Diferencia | Partidas ganadas |
| --- | ---: | ---: | ---: | ---: |
| Solo palabras de 2 y 3 fichas | 639 | 241,1 | −416,2 | 0,0 % |
| Hasta el 25 % de los puntos | 36.429 | 392,9 | −169,5 | 6,5 % |
| Hasta el 50 % | 103.416 | 445,0 | −83,9 | 22,0 % |
| Hasta el 75 % | 188.266 | 476,8 | −32,4 | 38,6 % |
| Hasta el 90 % | 238.631 | 490,8 | −13,4 | 46,2 % |

Las cifras completas están en [results/](results/), y el método, sus límites y las ideas abiertas en [docs/method.md](docs/method.md).

## Uso

Requiere Go 1.26 o posterior y los dos archivos del léxico, que **no se incluyen** (ver [lexicon/README.md](lexicon/README.md)).

```sh
git clone --recurse-submodules https://github.com/DavierSB/polilexico-game-simulation
cd polilexico-game-simulation
go build -o bin/ ./cmd/...
```

Sin más opciones, el programa muestra solo un resumen, sin palabras:

```sh
bin/simulate -games 10000
```

Con `-words` guarda además la lista de palabras con sus frecuencias:

```sh
bin/simulate -games 1000000 -workers 8 -words palabras.csv
bin/simulate -games 20000 -words - -by scrabbles -top 50 -min-length 7 -max-length 8
```

| Opción | Efecto |
| --- | --- |
| `-games` | Número de partidas |
| `-workers` | Partidas en paralelo; no altera el resultado |
| `-seed` | La misma semilla produce las mismas partidas |
| `-words` | Archivo CSV para la lista de palabras (`-` = pantalla) |
| `-by` | Orden: `total` (apariciones), `main` (como palabra principal), `scrabbles` o `points` |
| `-top`, `-min` | Solo las N primeras; solo las que alcanzan un mínimo |
| `-min-length`, `-max-length` | Longitud en fichas (CH, LL y RR cuentan como una) |

Los duelos con vocabulario limitado se repiten en dos pasos. Las familias son archivos CSV de dos columnas (palabra, familia), como los que exporta [polilexico-word-families](https://github.com/DavierSB/polilexico-word-families):

```sh
bin/vocabularies -words palabras.csv -families vocabulary_verbal.csv,vocabulary_noverbal.csv -by points -out out
bin/limited -games 2000 -vocabulary out/points-50.txt
```

## Organización

| Carpeta | Contenido |
| --- | --- |
| `cmd/simulate` | Simulación y lista de frecuencias |
| `cmd/vocabularies` | Vocabularios que cubren un porcentaje de los puntos o de las apariciones |
| `cmd/limited` | Duelo entre HastyBot y un jugador de vocabulario limitado |
| `internal/` | Mesa de juego, conteo y reparto del trabajo |
| `third_party/macondo` | [macondo](https://github.com/domino14/macondo), el motor de juego, en una versión fija |

## Licencia

© 2026 Davier Sánchez Bello. GPL-3.0 o posterior, igual que macondo. El léxico FILE2017 pertenece a la FISE y no forma parte de este repositorio.
