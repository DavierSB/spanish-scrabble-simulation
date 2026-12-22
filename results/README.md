# Resultados

Solo hay cifras agregadas: ninguna palabra ni ningún tablero.

| Archivo | Contenido |
| --- | --- |
| `million-games-by-length.csv` | Un millón de partidas: palabras distintas, apariciones, scrabbles y puntos por longitud |
| `million-games-concentration.csv` | Qué parte del total reúnen las N palabras más frecuentes, y cuántas veces apareció la que ocupa el puesto N |
| `limited-vocabularies.csv` | Duelos entre HastyBot y un jugador de vocabulario limitado, 2.000 partidas por fila |

## Huellas

La lista de palabras con sus frecuencias no se publica. Su huella SHA-256 permite demostrar más adelante que existía y que no ha cambiado.

| Archivo | Partidas | Palabras | SHA-256 |
| --- | ---: | ---: | --- |
| Lista de la corrida de un millón (8 de septiembre de 2026) | 1.000.000 | 320.260 | `76c2cef61c69902f06f07f7ee78332f987edd4c7d0c3ffd6560981e5b12d4430` |
| `simulate -games 1000 -seed 1 -words ref.csv` | 1.000 | 16902 | `afe5a7cfbf49d1c31b2b6e6cd970c1ac416bdd9306eeff9f82dbeb0a2abf1a1e` |

La segunda huella sirve para comprobar una instalación: con el mismo léxico y la misma versión de macondo, el archivo debe salir idéntico byte a byte.
