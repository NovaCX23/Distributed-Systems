# Lab 5 — Rendezvous

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_5.pdf)

## Pe scurt

Avem mai mulți roboți identici, împrăștiați în plan, care vor să se **întâlnească într-un singur
punct**. Niciunul nu vede toată rețeaua: un robot comunică doar cu cei aflați la o distanță mai
mică decât raza **R**. Roboții nu au memorie, deci decid doar pe baza a ce văd la pasul curent.

Fiecare robot repetă un ciclu **Look–Compute–Move**:

| Fază | Algoritmul de averaging |
|------|-------------------------|
| Look | află pozițiile vecinilor din raza R |
| Compute | `nou = (pos + Σ vecini) / (1 + nr. vecini)` |
| Move | `pos = nou` |

Ce trebuie avut în vedere:

- graful vecinilor se **recalculează la fiecare iterație**, pentru că roboții se mișcă;
- roboții ajunși (aproape) în același punct se **comprimă** într-unul singur (toleranță `E`);
- algoritmul se oprește când a rămas un singur punct sau după `MAX_ITER` iterații. Dacă grupuri
  de roboți nu se văd între ele, se formează mai multe **clustere** și nu avem rendezvous.

## Exercițiu

```sh
go run 1.go < input1.txt
```

`input1.txt` conține exemplul din PDF: pe prima linie numărul de roboți, apoi coordonatele `x y`.
Cu `R = 16`, cei 6 roboți se întâlnesc după 2 iterații:

```
Iteratii: 2
Rendezvous in punctul (9.8833, 8.5833)
```
