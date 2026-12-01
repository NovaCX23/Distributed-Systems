# Lab 3 — Ceasuri

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_3.pdf)

## Pe scurt

Fiecare calculator are propriul ceas, iar ceasurile derivă diferit. Avem două variante:

- **ceasuri fizice** — încercăm să aducem ceasurile cât mai aproape de timpul real;
- **ceasuri logice** — renunțăm la timpul real și păstrăm doar **ordinea** evenimentelor care
  se pot influența.

### Algoritmul lui Cristian (baza NTP)

Clientul întreabă un server de timp și notează patru momente:

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server
    Note left of C: T1
    C->>S: request
    Note right of S: T2
    Note right of S: procesare
    Note right of S: T3
    S->>C: response (T2, T3)
    Note left of C: T4
```

$$\theta = \frac{(T_2 - T_1) + (T_3 - T_4)}{2} \qquad \delta = (T_4 - T_1) - (T_3 - T_2)$$

- **θ** e decalajul estimat al clientului față de server, iar corecția e `offset += θ`;
- **δ** e timpul petrecut efectiv în rețea (round-trip fără procesarea serverului).

Formula presupune că drumul dus și cel întors durează la fel. Cu cât δ e mai mic, cu atât
asimetria posibilă e mai mică, deci **măsurătoarea cu δ minim dă cea mai bună estimare** (asta
arată punctul b).

### Ceasuri Lamport

Relația **happens-before** (`a → b`): `a` e înaintea lui `b` în același proces, sau `a` e
trimiterea unui mesaj și `b` primirea lui (plus tranzitivitate). Regulile:

1. înainte de fiecare eveniment: `C = C + 1`;
2. la trimitere, mesajul primește timestamp-ul `ts = C`;
3. la primire: `C = max(C, ts) + 1`.

Garanția e `a → b ⇒ C(a) < C(b)`. Reciproca nu e adevărată: două evenimente concurente pot avea
orice valori. Pentru o ordine **totală** se departajează după id-ul procesului. Ceasurile
vectoriale (tot în PDF) rezolvă și reciproca, cu costul unui vector de N valori pe mesaj.

## Exerciții

| # | Ce face | Rulare |
|:-:|---------|--------|
| 1 | clientul are offset de 500 ms; (a) o măsurătoare Cristian, (b) 10 măsurători și o păstrăm pe cea cu δ minim | `go run 1.go` |
| 2 | trei procese în inel `P1 → P2 → P3 → P1` cu ceasuri Lamport; evenimentele afișate în ordine `(timp, proces)` | `go run 2.go` |

Rezultatele variază de la o rulare la alta (întârzierile sunt aleatoare). Un exemplu pentru ex. 1:

```
a) Delta: 21.1ms   Theta: -502.0ms   Offset + corectie: -2.0ms
b) Delta min: 7.9ms   Theta: -500.3ms   Offset + corectie: -0.3ms
```
