# FloodSet s-robust – Go Implementation

## Descriere

Acest proiect implementează algoritmul **FloodSet s-robust** pentru un sistem distribuit sincron, reprezentat printr-un graf orientat tare conex, în prezența defectelor de tip crash.

Fiecare nod deține inițial un token propriu, reprezentat printr-o pereche `(id, value)`. Pe parcursul execuției, nodurile transmit informațiile din memoria lor către vecini și actualizează memoria prin reuniunea informațiilor primite.

## Funcționalități

- Reprezentarea sistemului distribuit printr-un graf orientat.
- Calcularea diametrului grafului folosind BFS.
- Verificarea conexiunii tari a grafului.
- Inițializarea memoriei fiecărui nod cu propriul token.
- Simularea aleatorie a defectelor de tip crash.
- Transmiterea și reunirea informațiilor între noduri.
- Afișarea memoriei finale a unui nod corect.

## Tehnologii utilizate

- Limbaj de programare: Go (Golang)
- Structuri de date: struct, slice, map
- Algoritmi: BFS, FloodSet
- Biblioteci: fmt, bufio, os, math/rand, sort

## Formatul inputului

Datele de intrare sunt citite de la tastatură folosind redirectarea unui fișier.

Format:

1. Prima linie: `n s` – numărul de noduri și numărul maxim de defecte.
2. A doua linie: valorile inițiale ale token-urilor.
3. Următoarele `n` linii: listele de adiacență ale nodurilor.

### Exemplu input

```text
8 4
100 200 300 400 500 600 700 800
1 2 3 4 5
2 3 4 5 6
3 4 5 6 7
4 5 6 7 0
5 6 7 0 1
6 7 0 1 2
7 0 1 2 3
0 1 2 3 4
```

## Rulare

Pentru compilarea și executarea programului:

```bash
go run flood_sr.go < input.txt
```

## Formatul outputului

Programul afișează:
- Diametrul grafului.
- Iterația la care se oprește algoritmul.
- Numărul de noduri care au intrat în crash.
- Memoria finală a unui nod corect, sub forma perechilor `(id, value)`, sortate după ID.

### Exemplu output

```text
Diametrul grafului: 2
Iteratia de oprire: 10
Numar noduri crash: 3
Memoria finala a nodului corect:
(0, 100) (1, 200) (2, 300) (3, 400) (4, 500) (5, 600) (6, 700) (7, 800)
```

## Structura proiectului

├── flood_sr.go
├── input.txt
└── readme.md
```

## Observații

- Nodurile care intră în crash nu mai transmit mesaje.
- Numărul de defecte nu depășește valoarea `s`.
- Graful trebuie să fie orientat tare conex.
- Ordinea perechilor din memoria finală este crescătoare după ID.

## Autor

Proiect realizat în limbajul Go pentru exercițiul FloodSet s-robust.
