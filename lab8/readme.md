# Remote-write Protocol – Go Implementation

## 📌 Descriere

Acest proiect implementează protocolul **Remote-write (varianta blocantă)** pentru un sistem distribuit format din `n` noduri care comunică prin canale Go (`chan Message`).

Nodul `0` are rolul de nod principal (**Primary**), iar nodurile `1, 2, ..., n-1` sunt replici de backup.

Fiecare nod menține o copie locală a variabilei întregi `x`, inițializată cu valoarea `0`.

Protocolul garantează că o operație de scriere este finalizată numai după ce toate replicile backup au primit actualizarea și au trimis confirmarea ACK.

## ⚙️ Funcționalități

- Citirea valorii din replica locală a unui nod.
- Redirecționarea cererilor de scriere către nodul principal.
- Actualizarea variabilei locale pe nodul principal.
- Transmiterea valorii actualizate către toate replicile backup.
- Așteptarea confirmărilor ACK de la toate replicile.
- Procesarea secvențială a operațiilor.

## 🛠️ Tehnologii utilizate

| Tehnologie | Utilizare |
|---|---|
| Go (Golang) | Limbaj de programare |
| Goroutines | Execuția concurentă a nodurilor |
| Channels | Comunicarea între noduri |
| Struct | Reprezentarea mesajelor |
| ACK | Confirmarea actualizărilor |

## 📥 Formatul inputului

Prima linie conține două valori:

- `n` – numărul de noduri.
- `m` – numărul de operații.

Următoarele `m` linii conțin comenzile:

| Comandă | Descriere |
|---|---|
| `R id` | Citește valoarea din replica locală a nodului `id`. |
| `W id val` | Scrie valoarea `val` prin nodul `id`. |

### Exemplu input

```text
3 5
R 1
W 2 42
R 1
W 0 99
R 2
```

## ▶️ Rulare

Executarea programului folosind redirecționarea inputului:

```bash
go run remote_write.go < input.txt
```

### Output așteptat

```text
0
42
99
```

## 🔄 Funcționarea protocolului

Protocolul Remote-write funcționează în următoarele etape:

1. Nodul `0` este întotdeauna nodul principal.
2. Cererile de citire sunt executate direct pe replica locală a nodului solicitat.
3. Cererile de scriere primite de un nod backup sunt redirecționate către nodul principal.
4. Nodul principal actualizează valoarea locală a variabilei `x`.
5. Nodul principal transmite noua valoare tuturor replicilor backup.
6. Fiecare replică actualizează copia locală și trimite un mesaj ACK.
7. Nodul principal așteaptă toate confirmările înainte de a considera scrierea finalizată.

## 📂 Structura proiectului

```text
remote-write/
│
├── remote_write.go
├── input.txt
└── README.md
```

## 🎯 Scopul proiectului

Scopul implementării este înțelegerea mecanismului de replicare sincronă prin protocolul Remote-write și a modului în care mesajele ACK asigură finalizarea operațiilor de scriere.

---

**Proiect realizat în Go – Sisteme Distribuite.**
