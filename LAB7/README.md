# Lab 7 — Defecte bizantine

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_7.pdf)

## Pe scurt

Un nod **bizantin** nu doar cade, ci **minte**: poate trimite valori diferite unor noduri
diferite, ca să le facă să nu se mai pună de acord. E cel mai general model de defect, deci un
algoritm care îl tolerează le tolerează pe toate.

**Teorema (Lynch):** fără semnături criptografice, consensul cu `s` noduri bizantine e posibil
doar dacă `n > 3s`. ByzFlood cere ceva mai mult, `n > 4s`.

### ByzFlood (variantă de Phase King)

Scopul e ca toate nodurile corecte să decidă aceeași valoare binară: majoritatea voturilor
inițiale. Algoritmul are `s + 2` faze, iar fiecare fază `t` are două runde:

| Runda | Ce se întâmplă |
|-------|----------------|
| 1. vot | fiecare nod difuzează `x_i`; fiecare calculează valoarea majoritară `Majority` și de câte ori a apărut, `mult` |
| 2. king | nodul `P_t` (king-ul fazei) difuzează `Majority`-ul lui ca `Tie` |

Actualizare: `x_i = Majority` dacă `mult > n/2 + s`, altfel `x_i = Tie` (valoarea king-ului).

**De ce merge:**

- **pragul `n/2 + s`** — dacă un nod corect vede o majoritate atât de mare, chiar scăzând cele `s`
  voturi bizantine rămân peste `n/2` voturi corecte pentru aceeași valoare. Atunci toți ceilalți
  corecți (inclusiv king-ul) au aceeași majoritate, iar un king malițios nu poate strica o
  majoritate deja formată;
- **`s + 2` faze cu king-i diferiți** — cu cel mult `s` noduri bizantine, măcar un king e
  corect. În faza aceea, toate nodurile corecte ajung la aceeași valoare și rămân acolo.

## Exercițiu

```sh
go run 1.go < input1.txt   # exemplul din PDF: n = 11, s = 2 -> 0
go run 1.go < input2.txt   # n = 13, s = 3, majoritate de 1 -> 1
```

Format input: `n s`, apoi cele `n` voturi inițiale (0/1). Nodurile bizantine se aleg aleator.
În runda 1 trimit fiecărui nod o valoare aleatoare, iar când ajung king, trimit `Tie`-uri
contradictorii.

```
Nodul 6 este bizantin
Nodul 3 este bizantin
Algoritmul s-a oprit la iteratia: 4
Valoarea de consens: 0
```
