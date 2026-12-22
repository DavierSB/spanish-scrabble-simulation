# Método

## Las partidas

Los dos jugadores son HastyBot, el bot de macondo que elige en cada turno la jugada de mayor *equity*: los puntos que anota más el valor estimado de las fichas que conserva. No mira turnos futuros. Se eligió por velocidad: unas 330 partidas por segundo en un ordenador de 8 núcleos, que permiten llegar al millón en menos de una hora. A cambio, las frecuencias describen el juego de un bot que conoce todo el diccionario, no el de una persona.

Cada partida recibe su propia semilla, el SHA-256 de la semilla general y del número de partida. Por eso el resultado no depende del número de hilos ni del orden en que terminan.

## Qué se cuenta

| Columna | Significado |
| --- | --- |
| `total_appearances` | Veces que la palabra se formó, como principal o como cruce |
| `main_appearances` | Veces que fue la palabra principal de la jugada |
| `main_bingo_appearances` | De esas, cuántas usaron las siete fichas (scrabble) |
| `main_points` | Puntos de las jugadas en que fue la palabra principal |
| `main_bingo_points` | De esos, los conseguidos con scrabble |

Los puntos de una jugada se atribuyen enteros a su palabra principal, aunque los cruces también puntúen. Es una simplificación deliberada y tiene una consecuencia: las palabras que casi siempre se forman como cruce quedan mal situadas al ordenar por puntos. Por eso existe también el orden por apariciones totales.

Los dígrafos aparecen entre corchetes (`[CH]`, `[LL]`, `[RR]`) y cuentan como una ficha.

## Vocabularios limitados

La pregunta es cuántas palabras hay que saber para competir. Se procede así:

1. Las palabras observadas se agrupan en familias; las que no tienen familia forman una propia.
2. Las familias se ordenan por la suma de los puntos (o de las apariciones) de sus miembros.
3. Se toman las primeras hasta cubrir el 25, 50, 75 o 90 % del total, y se añaden todas las palabras de 2 y 3 fichas.
4. El jugador limitado recibe las jugadas ordenadas por equity y hace la primera cuyas palabras, incluidos los cruces, conoce todas. Pasar o cambiar siempre está permitido.

Los dos jugadores se alternan el primer turno.

| Orden | Cobertura | Palabras | Puntos | Diferencia | Ganadas |
| --- | ---: | ---: | ---: | ---: | ---: |
| Puntos | 25 % | 36.429 | 392,9 | −169,5 | 6,5 % |
| Puntos | 50 % | 103.416 | 445,0 | −83,9 | 22,0 % |
| Puntos | 75 % | 188.266 | 476,8 | −32,4 | 38,6 % |
| Puntos | 90 % | 238.631 | 490,8 | −13,4 | 46,2 % |
| Apariciones | 25 % | 1.297 | 253,9 | −396,6 | 0,0 % |
| Apariciones | 50 % | 14.272 | 338,6 | −259,1 | 1,6 % |
| Apariciones | 75 % | 98.260 | 444,0 | −80,5 | 24,4 % |
| Apariciones | 90 % | 193.320 | 480,1 | −24,4 | 42,5 % |

A igual número de palabras los dos órdenes rinden de forma parecida (unas 100.000 palabras dan entre el 22 y el 24 % de victorias). Los porcentajes de cobertura no son comparables entre sí, porque las palabras cortas acumulan apariciones pero pocos puntos.

## Reproducibilidad

La corrida original de un millón de partidas (8 de septiembre de 2026) se hizo con una versión anterior del programa que no fijaba la semilla. **No puede repetirse palabra por palabra; sí estadísticamente.** Las corridas de este repositorio, en cambio, son exactas.

Comprobaciones hechas:

- **Hilos.** Con la misma semilla, 1.500 partidas con 1 y con 5 hilos dan el mismo archivo.
- **Frente al millón original.** 15.000 partidas nuevas dan 20,91 jugadas y 6,24 scrabbles por partida (20,93 y 6,23 en el original). En las 2.208 palabras con al menos 20 apariciones esperadas, la desviación respecto al original tiene media −0,04 y desviación típica 1,000 en unidades de error estándar: la que produce el azar.
- **Vocabularios limitados.** Los duelos originales usaron una corrida de un millón anterior (29 de agosto, 319.802 palabras). Con la del 8 de septiembre los vocabularios cambian en torno al 1 % o menos de tamaño, y cuatro duelos repetidos a 500 partidas dan resultados compatibles: 0,0, 24,0, 48,6 y 24,4 % de victorias, frente a 0,0, 22,0, 46,2 y 24,4 %.

## Límites

- Las palabras muy raras se miden mal: 45.977 aparecieron una sola vez en un millón de partidas. Entre ellas el orden es ruido.
- La frecuencia mide lo jugable que es una palabra, no lo conocida que es. Una lista de estudio debería combinar ambas cosas.
- Con dos jugadores expertos el tablero se desarrolla de otra manera que entre aficionados.

## Ideas abiertas

- Repetir la medición con el bot [Gitana](https://github.com/DavierSB/gitana-scrabble-bot), que juega mejor los finales, y ver si cambia el orden de las palabras cortas.
- Repartir los puntos entre la palabra principal y los cruces.
- Hacer jugar entre sí a dos jugadores de vocabulario limitado, para obtener frecuencias más cercanas a las de una mesa real.
