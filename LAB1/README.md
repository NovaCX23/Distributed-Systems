# Lab 1 — Introducere în Go

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_1.pdf)

## Pe scurt

Go e un limbaj compilat, cu tipuri statice și garbage collector, gândit pentru programe
concurente. Pentru laboratorul ăsta contează câteva lucruri care diferă de C++:

- **array vs slice** — `[5]int` are dimensiune fixă și face parte din tip; `[]int` e o „fereastră”
  peste un array, care crește cu `append`. Aproape mereu lucrăm cu slice-uri.
- **slice-urile împart memoria** — `v[:i]` și `v` folosesc același array dedesubt, de aceea
  `append(v[:i], v[i+1:]...)` șterge un element pe loc.
- **map** — `map[K]V`; citirea unei chei lipsă întoarce valoarea zero, iar `v, ok := m[k]`
  spune dacă cheia există. Ordinea de iterare e aleatoare.
- **un singur `for`** — e și `while` (`for cond {}`), și `for` clasic, și `for i, x := range v`.

## Exerciții

| # | Ce face | Rulare |
|:-:|---------|--------|
| 1 | verifică dacă un număr e prim (împărțitori impari până la √x) | `go run 1.go` |
| 2 | bubble sort pe un array | `go run 2.go` |
| 3 | slice cu numerele pare dintr-un șir | `go run 3.go` |
| 4 | șterge elementul de la un index citit, păstrând ordinea | `go run 4.go` |
| 5 | inversează un slice de string-uri pe loc | `go run 5.go` |
| 6 | numele din map, sortate descrescător după înălțime | `go run 6.go` |
| 7 | frecvența cuvintelor dintr-un fișier | `go run 7.go` (citește `input7.txt`) |
| 8 | grupează angajații pe departamente (`map[int][]string`) | `go run 8.go` |
| 9 | perechile de indici cu suma `s`, în O(n) | `go run 9.go < input9.txt` |

**Ex. 9** — pentru fiecare `v[i]` caut în map complementul `s - v[i]` printre elementele deja
văzute, deci o singură trecere prin vector:

```
input9.txt          output
6 15                1 3     (7 + 8)
2 7 11 8 4 9        2 4     (11 + 4)
```
