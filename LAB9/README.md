# Lab 9 — Editare colaborativă

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_9_ro.pdf)

## Pe scurt

Mai mulți utilizatori editează același document în același timp (Google Docs, Overleaf). E
**replicare optimistă**: fiecare client are o copie locală, aplică imediat ce scrie și trimite
modificările mai târziu.

Problema apare la operațiile **concurente** (create din aceeași stare). Pozițiile lor sunt valide
doar în starea de start, deci aplicate una după alta, nemodificate, pot lovi alt caracter:

```
S0 = "abc"
P1: ins(0,'X') -> "Xabc"      P2: del(2) -> "ab"
P1 aplică del(2) -> "Xac"     P2 aplică ins(0,'X') -> "Xab"    // divergență
```

### Operational Transformation

Înainte să aplici o operație primită, o **transformi** față de cele concurente aplicate deja local.
`IT(a, b)` întoarce varianta lui `a` care, aplicată după `b`, are același efect pe care `a` l-ar fi
avut înaintea lui `b`:

| `a` vs `b` | Regula |
|------------|--------|
| ins vs ins | `p+1` dacă `b` e înainte (la poziții egale câștigă id-ul mai mic) |
| ins vs del | `p-1` dacă `b` șterge înainte |
| del vs ins | `p+1` dacă `b` inserează înainte sau pe aceeași poziție |
| del vs del | `p-1` dacă `b` șterge înainte; `noop` dacă șterg același caracter |

### Algoritmul cu server central

1. **local** — clientul aplică operația pe copia lui și o pune în buffer;
2. **trimitere** — la sincronizare trimite buffer-ul serverului, care aplică fiecare operație și o
   dă mai departe celorlalți clienți;
3. **recepție** — o operație `S` de la server e concurentă cu tot ce e în buffer, așa că se
   parcurge buffer-ul: fiecare `L` devine `IT(L, S)` (pentru server), iar `S` devine `IT(S, L)`
   (pentru replica locală).

Pentru că totul se întâmplă pe rând, fără întârzieri, serverul nu transformă nimic.

## Implementare

- serverul și fiecare client sunt goroutine cu canalul lor; `main` trimite comenzile și așteaptă
  răspunsul pe `Reply`, ca în [Lab 8](../LAB8);
- documentul e `[]rune`, ca să meargă și cu caractere UTF-8 (`ș`, `ă`);
- la `SYNC`, serverul trimite operația pe rând fiecărui alt client și așteaptă confirmarea, deci
  când `main` trece la comanda următoare toate replicile sunt actualizate.

## Exercițiu

```sh
go run 1.go < input1.txt   # "Xab" "a" "Xa" "Xa"
go run 1.go < input2.txt   # "ab" "aYbc" "aXbc" "aYXb" "aYXb" "aYXb"
```

Format input: `n m`, apoi `m` comenzi: `INS id pos char`, `DEL id pos`, `READ id`, `SYNC`.
În `input2.txt`, clienții 1 și 2 inserează concurent pe poziția 1, iar `Y` (clientul 1) ajunge
înaintea lui `X` (clientul 2).
