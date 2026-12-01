# Lab 6 — Defecte crash

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_6.pdf)

## Pe scurt

Cu cât un sistem are mai multe noduri, cu atât e mai probabil ca unul să cadă. Modelele de
defecte, de la cel mai blând la cel mai rău:

```
Crash  ⊂  Omisiune  ⊂  Crash cu revenire  ⊂  Bizantin
```

Un algoritm care tolerează un model le tolerează și pe cele incluse în el. Aici ne ocupăm de
**crash**: nodul se oprește definitiv și nu mai trimite nimic (bizantinele sunt în [Lab 7](../LAB7)).

### FloodSet s-robust

Scopul e ca toate nodurile corecte să ajungă la **aceeași memorie**, chiar dacă până la `s`
noduri cad pe parcurs. Fiecare nod pornește cu `M_i = {(i, v_i)}` și, la fiecare iterație
sincronă:

1. trimite `M_i` tuturor vecinilor;
2. reunește tot ce a primit: `M_i = M_i ∪ U`;
3. se oprește când `t > (s + 1) · diam(G)`.

**De ce `(s + 1) · diam(G)`?** Împărțim execuția în `s + 1` „blocuri” de câte `diam(G)` iterații.
Cum pot exista cel mult `s` crash-uri, măcar un bloc trece fără niciun defect. În blocul acela,
`diam(G)` iterații ajung ca informația să se răspândească la toate nodurile corecte, deci după el
toate memoriile corecte sunt identice.

> Dacă un nod cade înainte să-și fi trimis token-ul, perechea lui se poate pierde complet.
> Algoritmul e tot corect: important e ca **toate** nodurile corecte să aibă aceeași memorie.

## Exercițiu

```sh
go run 1.go < input1.txt   # n = 7, s = 3
go run 1.go < input2.txt   # n = 8, s = 4
```

Format input: `n s`, apoi cele `n` token-uri, apoi lista de adiacență a fiecărui nod. Crash-urile
se aleg aleator (cel mult unul pe iterație, maxim `s`), deci output-ul diferă între rulări:

```
Diametrul grafului: 2
Iteratia 4: nodul 2 a intrat in crash
Iteratia 7: nodul 7 a intrat in crash
Iteratia 11: nodul 4 a intrat in crash
Algoritmul s-a oprit la iteratia: 11
Memoria nodului 0:
(0, 100) (1, 200) (2, 300) (3, 400) (4, 500) (5, 600) (6, 700) (7, 800)
```
