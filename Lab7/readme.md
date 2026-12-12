Explicația algoritmului
Algoritmul folosește două runde pentru fiecare fază t.

Runda 1 – MaliciousBcastState
- Fiecare nod transmite starea sa tuturor celorlalte noduri.
- Nodurile corecte transmit valoarea reală.
- Nodurile bizantine pot transmite valori aleatorii diferite destinatarilor.
- Fiecare nod calculează majoritatea valorilor primite.
Runda 2 – MaliciousBcastTie
- Nodul t este liderul fazei.
- Liderul transmite valoarea majoritară calculată.
- Dacă liderul este bizantin, poate transmite valori contradictorii.
- Nodurile corecte își actualizează starea conform valorii Tie primite.
Condiția de funcționare:
\[
n > 4s
\]

unde:
- n = numărul total de noduri;
- s = numărul maxim de noduri bizantine.
