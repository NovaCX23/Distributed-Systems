# Lab 8 — Sisteme cu memorie partajată

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_8.pdf)

## Pe scurt

Fiecare nod are o **copie locală** a datelor: citirile se fac local, iar scrierile trebuie
propagate la celelalte copii. Fără un protocol, apar două probleme: citești o copie expirată sau
replici diferite aplică scrierile în ordini diferite.

| Model de consistență | Ce garantează |
|----------------------|---------------|
| strictă | orice citire vede ultima scriere în timp real; imposibil în practică |
| **secvențială** | toate nodurile văd scrierile în **aceeași ordine** |
| cauzală | doar scrierile legate cauzal trebuie văzute în aceeași ordine |
| eventuală | dacă nu mai vin scrieri, replicile ajung la aceeași valoare |

Ambele protocoale de mai jos folosesc o **replică primară** prin care trec toate scrierile.

### Remote-write: primarul e fix

```mermaid
sequenceDiagram
    participant C as Client
    participant L as Nod local
    participant P as Primar (nod 0)
    participant B as Backup-uri
    C->>L: W1 (scriere)
    L->>P: W2 (forward)
    P->>B: W3 (actualizează)
    B->>P: W4 (ACK)
    P->>L: W5 (gata)
    L->>C: W5
```

În **varianta blocantă** primarul trimite W5 abia după ce a primit toate ACK-urile. Când clientul
primește confirmarea, toate replicile au deja valoarea nouă.

### Local-write: primarul se mută

```mermaid
sequenceDiagram
    participant C as Client
    participant N as Nod nou
    participant V as Primar vechi
    participant B as Backup-uri
    C->>N: W1 (scriere)
    N->>V: W2 (cere x + rolul de primar)
    V->>N: x
    N->>C: W3 (confirmă imediat)
    Note over N,B: mai târziu, la SYNC
    N->>B: W4 (actualizează)
    B->>N: W5 (ACK)
```

Scrierea e rapidă (confirmare locală, fără să aștepte backup-urile), dar până la `SYNC`
celelalte noduri pot citi o valoare **expirată**. E modelul Git/Dropbox: lucrezi local și
sincronizezi după.

## Implementare

- fiecare nod e o goroutine care citește mesaje dintr-un canal propriu (`nodes[i]`); câmpul
  `Type` al mesajului e pasul din protocol (`R1`, `W1` … `W5`);
- `main` joacă rolul clientului: trimite operațiile pe rând și așteaptă răspunsul pe canalul
  `Reply` înainte de următoarea;
- în ex. 2, fiecare nod ține minte cine e primarul curent. La transfer, noul primar îi anunță pe
  toți (`PRIMAR`), iar `SYNC` e trimis la nodul 0, care îl dă mai departe primarului.

## Exerciții

| # | Protocol | Rulare | Output |
|:-:|----------|--------|--------|
| 1 | Remote-write (blocant) | `go run 1.go < input1.txt` | `0 42 99` |
| 2 | Local-write | `go run 2.go < input2.txt` | `0 25 25 25` |

Format input: `n m`, apoi `m` operații: `R id`, `W id val` și, la ex. 2, `SYNC`.
În ex. 2, `R 2` întoarce `0` după prima scriere pentru că backup-urile nu au primit încă
valoarea; după `SYNC`, toate nodurile au `25`.
