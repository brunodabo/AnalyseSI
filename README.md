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
| Go | 1.26+ (validé avec 1.27.5) |
| GUI | Wails v2.13.0 (WebView) |
| Frontend | HTML5, CSS3, JavaScript (vanilla) |
| Bundler | Vite 6 |
| Node.js | 20+ (validé avec 26.13) |
| SQLite | modernc.org/sqlite (pure Go) |

---

## Installation

```bash
git clone https://github.com/brunodabo/analysesi.git
cd analysesi
```

### Dépendances système

#### Arch Linux / Omarchy (poste de développement actuel)

```bash
omarchy pkg add go nodejs npm gtk3 webkit2gtk-4.1 pkgconf base-devel
```

> `base-devel` fournit `gcc` et `make`, requis pour la compilation cgo de Wails.
> `pkgconf` fournit `pkg-config`, utilisé par cgo pour localiser GTK et WebKitGTK.

Si vous préférez gérer Go avec [mise](https://mise.jdx.dev/) (déjà présent sur Omarchy) :

```bash
mise use -g go@1.27
go version   # doit afficher go1.27.x
```

> **Attention avec mise** : mise positionne `GOBIN` sur son propre répertoire
> `~/.local/share/mise/installs/go/<version>/bin`, qui **n'est pas dans le `PATH`**.
> Après un `go install`, pensez à ajouter ce répertoire au `PATH`, ou installez
> volontairement ailleurs :
> ```bash
> go build -o ~/.local/bin/wails github.com/wailsapp/wails/v2/cmd/wails
> ```

#### Ubuntu / Debian (24.04+)

```bash
sudo apt-get install -y build-essential libgtk-3-dev libwebkit2gtk-4.1-dev
```

> **Plus besoin du lien symbolique `webkit2gtk-4.0` → `webkit2gtk-4.1`.**
> Wails v2.13 active `webkit2gtk-4.1` via le tag de compilation `webkit2_41`,
> déclaré dans `wails.json` :
> ```json
> "build:tags": "webkit2_41"
> ```
> C'est la clé `build:tags` qui compte (et **non** `buildTags`) : avec l'ancienne
> clé, le tag est silencieusement ignoré et la compilation cgo échoue avec
> `Package webkit2gtk-4.0 was not found`.

### Installer la CLI Wails

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
wails version   # doit afficher v2.13.0
```

### Frontend

```bash
cd frontend && npm install && cd ..
```

> Les commandes `wails dev` et `wails build` exécutent `npm install` et
> `npm run build` automatiquement (voir `wails.json`), cette étape est donc
> surtout utile pour un IDE ou un `npm run dev` autonome.

---

## Utilisation

### Mode graphique

```bash
wails dev     # Mode développement (hot reload)
wails build   # Production → build/bin/analysesi
./build/bin/analysesi
```

Sur Hyprland/Wayland, le binaire utilise GTK + WebKitGTK, donc nativement Wayland.

### CLI (sans interface)

```bash
go run ./cmd/analysesi -input mon_modele.asi -syntax MySQL
```

| Option | Description | Valeurs |
|---|---|---|
| `-input` | Fichier `.asi` d'entrée | chemin |
| `-syntax` | Syntaxe SQL de sortie | `MySQL` (défaut), `PostgreSQL`, `OracleDB`, `SQLite` |

Exemple avec un modèle de test :

```bash
go run ./cmd/analysesi -input testdata/test-001.asi -syntax PostgreSQL
```

---

## Structure du projet

```
AnalyseSI/
├── analysesi.go              ← Point d'entrée Wails (GUI)
├── app.go                    ← Backend exposé au frontend
├── wails.json                ← Configuration Wails (build:tags webkit2_41)
├── mon_modele.asi            ← Modèle d'exemple
│
├── cmd/analysesi/
│   ├── main.go               ← CLI (génération SQL)
│   └── main_test.go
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
│   ├── index.html
│   ├── vite.config.js
│   ├── package.json
│   ├── src/
│   │   ├── main.js           ← Logique frontend + canvas
│   │   ├── style.css         ← Thème vert
│   │   ├── guide.html        ← Guide utilisateur
│   │   └── assets/logo.webp
│   ├── wailsjs/              ← Bindings Go → JS générés par Wails
│   └── dist/                 ← Build frontend
│
├── testdata/                 ← Fichiers .asi et .sql de test
├── docs/
│   ├── SPECIFICATION.md      ← Spécification technique détaillée
│   ├── ANALYSE.md            ← Analyse du code
│   └── GPL.txt               ← Licence
└── build/bin/                ← Binaire compilé
```

---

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
- **Table porteuse** : association N:N (ou n-aire), avec ou sans attributs → génère une table d'association
- **Association 1:N avec attributs** : les attributs sont repliés dans la table de l'entité côté « 1 » (celle qui porte la FK)

## Génération SQL

| Base | Types | AUTO_INCREMENT | FK |
|---|---|---|---|
| **MySQL** | INT, VARCHAR(n) | `AUTO_INCREMENT` (PK entière simple) | `ALTER TABLE ... ADD CONSTRAINT` |
| **PostgreSQL** | SERIAL, VARCHAR(n) | `SERIAL` (PK entière simple) | `ALTER TABLE ... ADD CONSTRAINT` |
| **OracleDB** | VARCHAR2(n) | Séquence + Trigger | `ALTER TABLE ... ADD CONSTRAINT` |
| **SQLite** | INTEGER, TEXT | `PRIMARY KEY` inline | `FOREIGN KEY` inline |

### Placement des clés étrangères (règles Merise)

La cardinalité portée par un lien `(min,max)` est le nombre d'occurrences de
**l'autre entité** associées à une occurrence de l'entité de ce lien. Exemple :
`CLIENT (0,N) — passer — (1,1) COMMANDE` se lit « un client passe 0 à N
commandes ; une commande est passée par exactement 1 client ».

| Cardinalités (côté A / côté B) | Transformation |
|---|---|
| `(x,N)` / `(y,N)` | table d'association N:N |
| `(x,N)` / `(y,1)` (et réciproque) | FK dans l'entité dont le lien a **max = 1**, référençant la PK de l'entité côté N ; `NOT NULL` si `y = 1`, nullable si `y = 0` |
| `(1,1)` / `(1,1)` | FK sur une seule des deux entités, `NOT NULL UNIQUE` |
| `(0,1)` / `(1,1)` (et réciproque) | FK dans l'entité `(1,1)`, `NOT NULL UNIQUE` |
| `(0,1)` / `(0,1)` | FK sur une des deux entités, nullable, `UNIQUE` |
| plus de 2 liens (n-aire) | table d'association avec une FK par entité |
| association avec attributs | 1:N ou 1:1 : attributs repliés dans la table qui porte la FK ; N:N ou n-aire : table d'association avec les attributs |

> Le placement ne dépend pas de l'ordre d'ajout des liens (ancien défaut : les
> associations 1:N dont le côté « 1 » était en `(0,1)` étaient classées à tort
> en 1:1 et la FK pouvait atterrir du côté N).

**Nommage des clés étrangères** :

- 1:N → `{PK_entite_N}` dans la table de l'entité côté « 1 » (ex. `id_client` dans `commande`)
- 1:1 → `{table_referencee}_{PK}` (ex. `client_id_client`)
- Plusieurs associations entre les mêmes entités : la première FK garde le nom simple, les suivantes portent le suffixe `_{association}` (ex. `id_e1`, `id_e1_a2`, `id_e1_a3`)
- Chaque FK référence la **clé primaire** de la table cible (`FOREIGN KEY (id_e1_a2) REFERENCES e1 (id_e1)`), y compris lorsque le nom de la colonne FK a été dédupliqué. Aucune colonne miroir n'est ajoutée à la table référencée.

**Tables à clé primaire composite** : une table d'association n'a pas
d'`AUTO_INCREMENT`/`SERIAL` (clé composée). L'auto-incrément n'est émis que
pour une clé primaire simple de type entier.

> **Limite connue** : si une entité possède plusieurs attributs identifiants
> (clé primaire composite), seule la première colonne identifiante est
> reprise dans les clés étrangères.

## Reverse engineering

AnalyseSI peut reconstruire un MCD à partir de :

- **Fichier `.asi`** : format natif (XML gzip)
- **Script `.sql`** : parse les `CREATE TABLE`, détecte les PK, FK et les FK implicites par conventions de nommage (`{table}_id`, `id_{table}`, `{table}_{pk}`)
- **Base SQLite** (`.db` / `.sqlite`) : connexion directe, extraction du schéma

---

## Tests

```bash
go test ./internal/... -count=1
```

---

## Dépannage

### `Package webkit2gtk-4.0 was not found` / `pkg-config --cflags ... webkit2gtk-4.0`

Le tag `webkit2_41` n'est pas appliqué. Vérifiez que `wails.json` contient bien
`"build:tags": "webkit2_41"` (et non `buildTags`), puis relancez la compilation.
L'en-tête de `wails build` doit afficher `Tags | [webkit2_41]`.

### `internal error: package "fmt" without types was imported from ...`

Incompatibilité entre la CLI Wails et Go 1.27 : la CLI v2.13.0 embarque
`golang.org/x/tools` v0.44.0, trop ancien pour lire les données d'export de Go 1.27.
Cette erreur vient de l'analyse statique (`go/packages`) exécutée par `wails build`,
y compris avec `-skipbindings`.

Recompiler la CLI Wails avec un `x/tools` récent :

```bash
mkdir -p /tmp/wailsbuild && cd /tmp/wailsbuild
go mod init wailsbuild
go get github.com/wailsapp/wails/v2@v2.13.0
go get github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
go get golang.org/x/tools@latest
go build -o ~/.local/bin/wails github.com/wailsapp/wails/v2/cmd/wails
```

`~/.local/bin` étant dans le `PATH` sur Omarchy, `wails` prend alors le dessus.

### `wails: command not found`

`go install` place le binaire dans `$(go env GOBIN)` (le `bin` de Go avec mise).
Ajoutez ce répertoire au `PATH` dans `~/.bashrc` :

```bash
export PATH="$(go env GOBIN):$PATH"
```

---

## Licence

GNU General Public License v2.0 — Voir `docs/GPL.txt`.

---

*Version 2026.0801 — README mis à jour le 2026-12-14 (poste Arch Linux / Omarchy).*

<!-- Environnement de validation : Omarchy 4.6.1 (Arch), Go 1.27.5 (mise),
     Wails CLI v2.13.0, Node.js 26.13.1 / npm 12.2.3, webkit2gtk 2.54.3, GTK 3.24.52.
     `go test ./internal/... -count=1` : OK — `wails build` : OK — CLI : OK. -->
