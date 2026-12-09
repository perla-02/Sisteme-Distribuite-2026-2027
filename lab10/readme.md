# Algoritmi Gossip – Sisteme Distribuite

Acest proiect are două exerciții.

Proiectul este realizat în limbajul **Go**.

## Exercițiul 1 – SI Anti-Entropy (Push)

În acest exercițiu, avem mai multe noduri.

- La început, un singur nod are informația.
- Fiecare nod infectat alege un vecin.
- Nodul trimite informația vecinului.
- Vecinul primește informația și devine infectat.
- Procesul continuă până când toate nodurile au informația.

**Date de intrare:**
```text
n m s
u1 v1
u2 v2
...
```

- `n` – numărul de noduri.
- `m` – numărul de muchii.
- `s` – nodul inițial.
- `u v` – două noduri conectate.

**Rezultat:**
- Numărul de runde.
- Numărul total de mesaje trimise.

## Exercițiul 2 – Average Gossip (Push-Pull)

În acest exercițiu, fiecare nod are o valoare.

- Alegem două noduri.
- Nodurile schimbă valorile.
- Calculăm media celor două valori.
- Ambele noduri primesc noua medie.
- Repetăm procesul de `k` ori.

Scopul este ca valorile nodurilor să devină egale.

**Date de intrare:**
```text
n k
x1 x2 ... xn
```

- `n` – numărul de noduri.
- `k` – numărul de pași.
- `xi` – valoarea inițială a fiecărui nod.

**Rezultat:**

Valorile finale ale tuturor nodurilor, cu 4 zecimale.

**Notă:** În acest exercițiu folosim un graf complet. Fiecare nod poate comunica cu orice alt nod.

## Tehnologii folosite

- Go (Golang)
- Goroutines
- Channels
- Algoritmi Gossip

## Cum rulăm proiectul?

Pentru exercițiul 1:

```bash
go run exercise1.go
```

Pentru exercițiul 2:

```bash
go run exercise2.go
```

## Autor

Proiect realizat pentru laboratorul de **Sisteme Distribuite – Laboratorul 10**.

