# Lab 2 — Comunicare inter-proces

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_2.pdf)

## Pe scurt

În Go, „procesele” unui sistem distribuit sunt simulate cu **goroutine** (funcții pornite cu
`go f()`), iar „rețeaua” dintre ele cu **canale**. Ideea limbajului: *nu comunica partajând
memorie, ci partajează memorie comunicând.*

| Construcție | Ce face |
|-------------|---------|
| `ch := make(chan T)` | canal **nebufferat**: `ch <- x` blochează până când cineva citește, deci trimiterea e și un punct de sincronizare |
| `make(chan T, k)` | canal **bufferat**: trimiterea blochează doar când sunt deja `k` mesaje în așteptare |
| `close(ch)` + `for x := range ch` | cel care trimite anunță că a terminat; cel care citește iese din buclă după ultimul mesaj |
| `select { case …: }` | așteaptă pe mai multe canale și îl ia pe primul gata |

Programul se termină când se termină `main`, chiar dacă alte goroutine mai rulează. De aceea
`main` trebuie să aștepte explicit (citind de pe un canal, cu `sync.WaitGroup` etc.).

## Exerciții

Toate se rulează cu `go run N.go`, fără input.

| # | Ce face |
|:-:|---------|
| 1 | o goroutine trimite „salut” către `main` |
| 2 | `main` trimite „salut” către o goroutine |
| 3 | `main` primește două mesaje pe același canal (bufferat) |
| 4 | o goroutine anunță `main` că a terminat, printr-un canal de `bool` (fără WaitGroup) |
| 5 | `send → receive → main`, lanț de două canale |
| 6 | doi roboți se întrec; `select` îl alege pe cel care ajunge primul |
| 7 | doi roboți își trimit coordonatele, închid canalul la final și raportează observer-ului |
