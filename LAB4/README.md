# Lab 4 — Alegerea liderului și vot majoritar

[← înapoi la cuprins](../README.md) · [enunț (PDF)](SD_lab_4.pdf)

## Pe scurt

### Alegerea liderului

Fiecare nod are un id unic, iar liderul e nodul cu **id-ul maxim**. Nimeni nu vede tot sistemul,
deci maximul se calculează distribuit, din mesaje între vecini.

- **Flooding în inel unidirecțional** — fiecare nod își trimite id-ul spre dreapta și dă mai
  departe doar id-urile mai mari decât al lui. Singurul id care face turul complet e maximul,
  iar nodul care își primește propriul id înapoi devine lider și anunță inelul (`Done`).

```mermaid
flowchart LR
    A((15)) --> B((3)) --> C((27)) --> D((8)) --> E((12)) --> F((5)) --> A
```

- **Flooding generalizat (graf tare conex)** — pe runde sincrone, fiecare nod trimite pe toate
  muchiile de ieșire cel mai mare id cunoscut și îl actualizează din ce primește. După
  **diam(G)** runde, maximul a ajuns peste tot. Nodul cu `max_id == id` e liderul.

### Vot majoritar prin flooding de medie

Fiecare nod pornește cu votul lui (0 sau 1) și, la fiecare rundă, își ia ca nouă stare media
dintre valoarea proprie și valorile vecinilor:

$$x_i(t+1) = \frac{1}{d_i + 1}\Big(x_i(t) + \sum_{j \in N_i} x_j(t)\Big)$$

Toate nodurile converg la aceeași valoare. Ca aceasta să fie exact **media voturilor**, matricea
de ponderi trebuie să fie dublu stocastică. De aceea am folosit un inel **bidirecțional**: toate
nodurile au același grad, deci ponderile sunt simetrice. Decizia finală: media > ½ ⇒ majoritatea
a votat DA.

## Exerciții

Toate se rulează cu `go run N.go`; datele sunt definite direct în cod.

| # | Ce face | Rezultat |
|:-:|---------|----------|
| 1 | flooding în inel cu id-urile `15 3 27 8 12 5` | liderul e `27` |
| 2 | flooding pe un graf tare conex cu 4 noduri (inel + muchia `1 → 3`), 4 runde | liderul e `40` |
| 3 | flooding de medie pe un inel bidirecțional cu voturile `1 1 0 1` | toate nodurile ajung la `0.750` ⇒ DA |
