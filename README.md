# Sisteme Distribuite — laboratoare

Soluțiile mele în **Go** pentru laboratoarele de Sisteme Distribuite. Fiecare laborator are
propriul folder, cu enunțul (PDF), codul și un README cu un breviar teoretic scurt, cât să se
înțeleagă ce se întâmplă fără să citești tot PDF-ul.

## Cuprins

| Lab | Temă | Ce am implementat |
|:---:|------|-------------------|
| [1](LAB1) | Introducere în Go | slice-uri, map-uri, sortări, two-sum în O(n) |
| [2](LAB2) | Comunicare inter-proces | goroutine, canale, `select`, roboți care comunică |
| [3](LAB3) | Ceasuri | sincronizare cu algoritmul lui Cristian, ceasuri logice Lamport |
| [4](LAB4) | Alegerea liderului și vot majoritar | flooding în inel, flooding în graf tare conex, flooding de medie |
| [5](LAB5) | Rendezvous | algoritmul de averaging pentru roboți |
| [6](LAB6) | Defecte crash | FloodSet s-robust |
| [7](LAB7) | Defecte bizantine | ByzFlood (variantă de Phase King) |
| [8](LAB8) | Memorie partajată | protocoalele Remote-write și Local-write |
| [9](LAB9) | Editare colaborativă | Operational Transformation cu server central |

## Firul roșu

Primele două laboratoare sunt despre unelte: Go și comunicarea prin canale, care ține locul
rețelei în toate simulările de după. De acolo, fiecare laborator adaugă câte o problemă reală a
sistemelor distribuite:

1. **timpul** — nodurile nu au un ceas comun, deci fie îl sincronizăm (Cristian), fie ne
   mulțumim cu ordinea evenimentelor (Lamport);
2. **coordonarea** — alegem un lider sau ajungem la o valoare comună fără lider (flooding,
   averaging, rendezvous);
3. **defectele** — consensul trebuie să reziste și când unele noduri cad (crash) sau mint
   (bizantine);
4. **datele replicate** — mai multe copii ale aceleiași variabile trebuie ținute consistente.

## Cum rulez

Fiecare exercițiu e un fișier separat `N.go` (cu `package main` propriu), deci se rulează
direct din folderul laboratorului:

```sh
cd LAB8
go run 1.go < input1.txt
```

Unde exercițiul citește date, inputul e în `inputN.txt`, lângă cod. Comanda exactă pentru
fiecare exercițiu e în README-ul laboratorului.

> Necesită Go 1.22+ (LAB1 folosește `range` peste un `int`).

## Structura unui laborator

```
LABx/
├── README.md       breviar + exercițiile cu comenzile de rulare
├── SD_lab_x.pdf    enunțul
├── 1.go, 2.go, …   câte un fișier pentru fiecare exercițiu
└── input*.txt      date de intrare (unde e cazul)
```
