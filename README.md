# AnalyseSI

Générateur de schéma SQL à partir d'une modélisation **Merise** (MCD → MPD → SQL).

---

## Fonctionnalités

- **Édition visuelle** d'entités, associations et attributs (Merise)
- **Génération SQL** multi-syntaxe : MySQL, PostgreSQL, OracleDB, SQLite
- **Reverse engineering** depuis un script SQL existant
- **Import/Export** au format `.asi` (compatible historique Java)
- **Import SQLite** direct depuis un fichier `.db` / `.sqlite`
- **Dictionnaire de données** intégré (avec autocomplétion des attributs libres à la saisie, et suppression en cascade depuis le dictionnaire)
- **Canvas interactif** : drag & drop, zoom, pan
- **Détection heuristique** des clés étrangères implicites
- **Guide utilisateur** intégré

## Stack

| Technologie | Version |
|---|---|
| Go | 1.26+ |
| GUI | Wails v2.13 (WebView) |
| Frontend | HTML5, CSS3, JavaScript (vanilla) |
| Bundler | Vite 6 |
| SQLite | modernc.org/sqlite (pure Go) |

## Installation

```bash
git clone https://github.com/brunodabo/analysesi.git
cd analysesi
```

### Dépendances système (Linux)

```bash
sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.0-dev
```

> **Note Ubuntu 24.04** : Wails cherche `webkit2gtk-4.0` mais le système fournit `webkit2gtk-4.1`.
> Créer un lien symbolique :
> ```bash
> sudo ln -sf /usr/lib/x86_64-linux-gnu/pkgconfig/webkit2gtk-4.1.pc \
>             /usr/lib/x86_64-linux-gnu/pkgconfig/webkit2gtk-4.0.pc
> ```

### Frontend

```bash
cd frontend && npm install && cd ..
```

## Utilisation

### Mode graphique

```bash
wails dev     # Mode développement (hot reload)
wails build   # Production
./build/bin/analysesi
```

### CLI (sans interface)

```bash
go run ./cmd/analysesi -input mon_modele.asi -syntax MySQL
```

## Structure du projet

```
AnalyseSI/
├── analysesi.go              ← Point d'entrée Wails (GUI)
├── app.go                    ← Backend exposé au frontend
├── wails.json                ← Configuration Wails
│
├── cmd/analysesi/main.go     ← CLI (génération SQL)
│
├── internal/
│   ├── model/                ← Modèle de données Merise (MCD, MPD)
│   ├── parser/               ← Parseur fichiers .asi
│   ├── sqlparser/            ← Reverse engineering SQL
│   ├── sqlgen/               ← Génération SQL multi-syntaxe
│   │   ├── sqlgen.go         ← Interface Generator + factory
│   │   ├── mysql.go
│   │   ├── postgresql.go
│   │   ├── oracle.go
│   │   └── sqlite.go
│   ├── transformer/          ← Transformation MCD → MPD
│   ├── asioutil/             ← Export/import .asi
│   └── sqlitedb/             ← Import base SQLite
│
├── frontend/                 ← Interface utilisateur (HTML/CSS/JS)
│   └── src/
│       ├── main.js           ← Logique frontend + canvas
│       ├── style.css         ← Thème vert
│       └── guide.html        ← Guide utilisateur
│
├── testdata/                 ← Fichiers .asi de test
└── docs/
    ├── SPECIFICATION.md       ← Spécification technique détaillée
    ├── ANALYSE.md            ← Analyse du code
    └── GPL.txt               ← Licence
```

## Modélisation Merise

Le moteur supporte le cycle complet :

```
MCD (Modèle Conceptuel)
    ↓  transformation
MPD (Modèle Physique)
    ↓  génération
SQL DDL (MySQL, PostgreSQL, OracleDB, SQLite)
```

### Concepts

- **Entité** : table (ex: `CLIENT`, `COMMANDE`)
- **Attribut** : colonne avec type SQL (ex: `id_client INT PK`)
- **Association** : relation entre entités avec cardinalités `(0,N)`, `(1,1)`, etc.
- **Lien** : relie une entité à une association avec des cardinalités
- **Dictionnaire** : catalogue central des attributs du modèle (les entrées deviennent orphelines et sont retirées automatiquement lorsqu'un attribut n'est plus utilisé par aucune entité ni association)
- **Table porteuse** : association avec attributs → génère une table N:N

## Génération SQL

| Base | Types | AUTO_INCREMENT | FK |
|---|---|---|---|
| **MySQL** | INT, VARCHAR(n) | `AUTO_INCREMENT` | `ALTER TABLE ... ADD CONSTRAINT` |
| **PostgreSQL** | SERIAL, VARCHAR(n) | `SERIAL` | `ALTER TABLE ... ADD CONSTRAINT` |
| **OracleDB** | VARCHAR2(n) | Séquence + Trigger | `ALTER TABLE ... ADD CONSTRAINT` |
| **SQLite** | INTEGER, TEXT | `PRIMARY KEY` inline | `FOREIGN KEY` inline |

**Nommage des clés étrangères** :

- `UN_N` / `ZERO_N` → `{PK_entite_N}` dans la table de l'entité « 1 » (ex. `id_client` dans `commande`)
- `UN_UN` / `ZERO_UN` → `{table}_{PK}` (ex. `client_id_client`)
- Plusieurs associations entre les mêmes entités : la première FK garde le nom simple, les suivantes portent le suffixe `_{association}` (ex. `id_e1`, `id_e1_a2`, `id_e1_a3`)
- Chaque FK référence la colonne **du même nom** dans la table référencée (`FOREIGN KEY (id_e1_a2) REFERENCES e1 (id_e1_a2)`) ; la colonne référencée est ajoutée à la table cible avec `UNIQUE` lorsqu'elle ne correspond pas à sa clé primaire

## Reverse engineering

AnalyseSI peut reconstruire un MCD à partir de :

- **Fichier `.asi`** : format natif (XML gzip)
- **Script `.sql`** : parse les `CREATE TABLE`, détecte les PK, FK et les FK implicites par conventions de nommage (`{table}_id`, `id_{table}`, `{table}_{pk}`)
- **Base SQLite** (`.db` / `.sqlite`) : connexion directe, extraction du schéma

## Tests

```bash
go test ./internal/... -count=1
```

## Licence

GNU General Public License v2.0 — Voir `docs/GPL.txt`.

---

*Version 2026.0801*
