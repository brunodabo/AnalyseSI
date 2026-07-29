# AnalyseSI — Spécification technique

> **Générateur de schéma SQL à partir d'une modélisation Merise**
> Version 2026.0801 — Août 2026

---

## 1. Présentation

AnalyseSI est un outil de **modélisation Merise** (MCD → MPD → SQL) qui permet de concevoir visuellement un modèle conceptuel de données et de générer automatiquement le script SQL correspondant pour **MySQL, PostgreSQL, OracleDB et SQLite**.

### 1.1 Fonctionnalités principales

- Édition visuelle d'entités, associations et attributs
- Génération SQL multi-syntaxe
- Reverse engineering à partir d'un script SQL existant
- Import/Export au format `.asi` (compatible historique Java)
- Recherche et filtrage d'entités
- Disposition automatique du graphe avec déplacement libre

---

## 2. Architecture

```mermaid
flowchart TB
    subgraph Frontend["Frontend Wails"]
        HTML["HTML / CSS / JS"]
        Canvas["Canvas 2D"]
    end
    subgraph Backend["Backend Go"]
        Model["internal/model"]
        Parser["internal/parser"]
        SQLParser["internal/sqlparser"]
        SQLGen["internal/sqlgen"]
        Transformer["internal/transformer"]
        ASIOut["internal/asioutil"]
        App["app.go (backend exposé)"]
    end
    Frontend <-->|Wails bindings| App
    App --> Model
    App --> Transformer
    App --> SQLGen
    App --> Parser
    App --> SQLParser
    App --> ASIOut
    Transformer --> Model
    SQLGen --> Model
    Parser --> Model
    SQLParser --> Model
    ASIOut --> Model
```

### 2.1 Stack technique

| Couche | Technologie |
|---|---|
| Langage | Go 1.26+ |
| GUI | Wails v2 + WebView2 (WebKit) |
| Frontend | HTML5, CSS3, JavaScript (vanilla) |
| Bundler | Vite 6 |
| Canvas | HTML5 Canvas 2D |
| Tests | Go testing (`package_test`) |

### 2.2 Structure du projet

```mermaid
flowchart TB
    subgraph root["AnalyseSI/"]
        direction TB
        A["analysesi.go · app.go · wails.json · go.mod / go.sum"]
        
        subgraph cmd["cmd/analysesi/"]
            CLI["main.go · CLI"]
        end
        
        subgraph internal["internal/"]
            direction TB
            M["model/ · Modèle Merise"]
            P["parser/ · Parseur .asi"]
            SP["sqlparser/ · Reverse SQL"]
            SG["sqlgen/ · Génération multi-syntaxe"]
            T["transformer/ · MCD → MPD"]
            AO["asioutil/ · Export/import .asi"]
        end
        
        subgraph front["frontend/"]
            F["index.html + src/main.js + src/style.css"]
        end
        
        TD["testdata/ · Fichiers .asi de test"]
        D["docs/ · Documentation"]
        B["build/ · Binaires compilés"]
    end
```

---

## 3. Modèle de données (Merise)

### 3.1 Concepts Merise

```mermaid
erDiagram
    CLIENT ||--o{ COMMANDE : "passe"
    CLIENT {
        int id_client PK
        varchar nom
    }
    COMMANDE {
        int id_commande PK
        date date
        int id_client FK
    }
```

Ou sous forme de graphe conceptuel (MCD) :

```mermaid
flowchart LR
    subgraph Client["Entité : CLIENT"]
        C1["🔑 id_client INT"]
        C2["nom VARCHAR(50)"]
    end
    subgraph Commande["Entité : COMMANDE"]
        O1["🔑 id_commande INT"]
        O2["date DATE"]
    end
    Assoc["Association : passe
         (date)"]
    Client --|0,N| Assoc
    Assoc --|1,1| Commande
```

### 3.2 Types Go

#### Entité (`model.Entity`)

```go
type Entity struct {
    Name       string      // Nom de l'entité (ex: "CLIENT")
    X, Y       int         // Position dans le canvas
    Attributes []Attribute // Attributs de l'entité
    Identifiers []string   // Codes des identifiants (PK)
}
```

#### Association (`model.Association`)

```go
type Association struct {
    Name       string      // Nom de l'association
    X, Y       int         // Position dans le canvas
    Attributes []Attribute // Attributs portés par l'association
}
```

#### Attribut (`model.Attribute`)

```go
type Attribute struct {
    Code         string // Identifiant unique (ex: "id_client")
    Name         string // Nom d'affichage
    Type         string // Type SQL (INT, VARCHAR, DATE, etc.)
    Size         int    // Taille (0 si non applicable)
    IsIdentifier bool   // Vrai si clé primaire
    InUse        bool   // Utilisé dans le MCD
}
```

#### Lien (`model.Link`)

```go
type Link struct {
    EntityName      string // Nom de l'entité liée
    AssociationName string // Nom de l'association
    CardMin         string // "0" ou "1"
    CardMax         string // "1" ou "N"
}
```

#### Table physique (`model.Table` - MPD)

```go
type Table struct {
    Name        string            // Nom de la table
    Columns     []Column          // Colonnes
    PrimaryKeys []string          // Noms des colonnes PK
    ForeignKeys map[string]string // colonne → table référencée
    X, Y        int               // Position dans le canvas
}
```

#### Colonne physique (`model.Column`)

```go
type Column struct {
    Name       string // Nom de la colonne
    Type       string // Type SQL
    Size       int    // Taille
    PrimaryKey bool   // Vrai si PK
    NotNull    bool   // Vrai si NOT NULL
}
```

---

## 4. Moteur de transformation (MCD → MPD)

### 4.1 Règles de transformation

Le moteur analyse les cardinalités des associations pour déterminer le type de transformation :

| Type d'association | Cardinalités Résultante |
|---|---|
| **PORTEUSE** | Nouvelle table avec FK vers chaque entité |
| **UN_N** | FK dans l'entité côté 1, référence l'entité côté N |
| **ZERO_N** | FK dans l'entité côté 1, nullable |
| **UN_UN** | FK dans une entité, référence l'autre |
| **ZERO_UN** | FK dans une entité, nullable |

```mermaid
flowchart TB
    subgraph MCD["Analyse des cardinalités"]
        direction TB
        C1["Nb liens > 2
ou attributs portés ?"] -->|"Oui"| PORTEUSE["PORTEUSE :
Table porteuse"]
        C1 -->|"Non"| C2["Analyse cardMin / cardMax"]
        C2 -->|"Tous cardMax = N"| PORTEUSE
        C2 -->|"Tous cardMax = 1"| C3["Présence de (0,1) ?"]
        C3 -->|"Oui"| ZERO_UN["ZERO_UN :
FK nullable"]
        C3 -->|"Non"| UN_UN["UN_UN :
FK sur une entité"]
        C2 -->|"Mixte"| C4["Présence de (0,N) ?"]
        C4 -->|"Oui"| ZERO_N["ZERO_N :
FK nullable"]
        C4 -->|"Non"| UN_N["UN_N :
FK dans entité côté 1"]
    end
```

### 4.2 Logique de classification

```go
func associationType(assoc *Association, mcd *MCDModel) string {
    // >2 liens ou attributs → toujours porteuse
    if len(links) > 2 || len(assoc.Attributes) > 0 { return "PORTEUSE" }

    // Analyse des cardinalités
    porteuse := true  // tous les cardMax = "N"
    unUn := true      // tous les cardMax = "1"
    zeroN := false    // au moins un (0,N)
    zeroUn := false   // au moins un (0,1)

    // Résultat
    if porteuse → "PORTEUSE"
    if zeroUn   → "ZERO_UN"
    if unUn     → "UN_UN"
    if zeroN    → "ZERO_N"
    else        → "UN_N"
}
```

### 4.3 Règles de nommage des FK

- **UN_N / ZERO_N** : `{PK_entite_N}` (sans préfixe), ajoutée dans la table de l'entité « 1 »
- **UN_UN / ZERO_UN** : `{table}_{PK}`
- **Déduplication** : si le nom par défaut existe déjà (plusieurs associations entre les mêmes entités), la première FK garde le nom simple et les suivantes portent le suffixe `_{nom_association}` (ex. `id_e1`, `id_e1_a2`, `id_e1_a3`)
- **Référence du même nom** : chaque FK référence la colonne **du même nom** dans la table référencée. Lorsque le nom de la FK est dédupliqué (`id_e1_a2`, `id_e1_a3`…), la colonne correspondante est aussi ajoutée à la table référencée, avec une contrainte `UNIQUE` (requise pour référencer une colonne qui n'est pas la clé primaire) :
  - `FOREIGN KEY (id_e1_a2) REFERENCES e1 (id_e1_a2)`

---

## 5. Générateur SQL

### 5.1 Architecture

```mermaid
flowchart TB
    subgraph SQLGen["internal/sqlgen/"]
        direction TB
        INT["sqlgen.go
┌─────────────────────┐
│  interface Generator │
│  + factory / register│
└─────────────────────┘"]
        
        subgraph Impl["Implémentations"]
            M["mysql.go · MySQLGen"]
            PG["postgresql.go · PostgreSQLGen"]
            O["oracle.go · OracleGen"]
            S["sqlite.go · SQLiteGen"]
        end
    end
    
    INT --> M
    INT --> PG
    INT --> O
    INT --> S
```

### 5.2 Interface

```go
type Generator interface {
    Name() string
    DropTable(tbl *Table) string
    CreateTable(tbl *Table, mpd *MPDModel) string
    ForeignKeys(tbl *Table, mpd *MPDModel) string
    TypesWithoutSize() map[string]bool
}
```

### 5.3 Syntaxes supportées

| Syntaxe | Types | AUTO_INCREMENT | FK | DROP TABLE |
|---|---|---|---|---|
| **MySQL** | INT, VARCHAR(n) | `AUTO_INCREMENT` | `ALTER TABLE ... ADD CONSTRAINT` | `DROP TABLE IF EXISTS` |
| **PostgreSQL** | INT→SERIAL, VARCHAR(n) | `SERIAL` / `BIGSERIAL` | `ALTER TABLE ... ADD CONSTRAINT` | `DROP TABLE IF EXISTS` |
| **OracleDB** | VARCHAR2(n) | Séquence + Trigger | `ALTER TABLE ... ADD CONSTRAINT` | Bloc PL/SQL |
| **SQLite** | INT→INTEGER, VARCHAR→TEXT | `PRIMARY KEY` inline | `FOREIGN KEY` inline | `DROP TABLE IF EXISTS` |

### 5.4 Exemples de sortie

**MySQL :**
```sql
CREATE TABLE client (
  id_client INT NOT NULL AUTO_INCREMENT,
  nom VARCHAR(50),
  PRIMARY KEY (id_client)
) ENGINE=InnoDB;

ALTER TABLE commande ADD CONSTRAINT FK_commande_id_client
  FOREIGN KEY (id_client) REFERENCES client (id_client);
```

**PostgreSQL :**
```sql
CREATE TABLE client (
  id_client SERIAL NOT NULL,
  nom VARCHAR(50),
  PRIMARY KEY (id_client)
);

ALTER TABLE commande ADD CONSTRAINT FK_commande_id_client
  FOREIGN KEY (id_client) REFERENCES client (id_client);
```

**OracleDB :**
```sql
DECLARE
  existe_client INTEGER ;
BEGIN
  SELECT count(*) INTO existe_client FROM user_tables
    WHERE table_name = upper('client') ;
  IF existe_client > 0 THEN
    EXECUTE IMMEDIATE 'DROP TABLE client CASCADE CONSTRAINTS' ;
  END IF ;
END ;

CREATE TABLE client (
  id_client INT NOT NULL,
  nom VARCHAR(50),
  PRIMARY KEY (id_client)
);
```

**SQLite :**
```sql
CREATE TABLE client (
  id_client INTEGER NOT NULL PRIMARY KEY,
  nom TEXT
);

CREATE TABLE commande (
  id_commande INTEGER NOT NULL PRIMARY KEY,
  id_client INTEGER,
  FOREIGN KEY (id_client) REFERENCES client (id_client)
);
```

---

## 6. Reverse engineering (SQL → MCD)

### 6.1 Parseur SQL (`internal/sqlparser/`)

Le parseur lit un script SQL DDL et extrait les tables, colonnes, PK et FK.

```go
func ParseSQL(input string) ([]ParsedTable, error)
func TablesToMCD(tables []ParsedTable) *MCDModel
```

**Capacités :**
- `CREATE TABLE` avec colonnes, types, tailles
- `PRIMARY KEY` (simple et composite)
- `FOREIGN KEY ... REFERENCES`
- `NOT NULL`, `AUTO_INCREMENT`, `SERIAL`
- Commentaires `--` et `#`
- Backticks `` ` `` pour noms protégés

**Détection des FK implicites** (par conventions de nommage, activée avec `TablesToMCDWithHeuristics` / `ImportDB`) :

| Convention | Exemple | Référence détectée |
|---|---|---|
| `{table}_id` | `client_id` | `CLIENT(id)` |
| `id_{table}` | `id_client` | `CLIENT(id_client)` |
| `{table}_{pk}` | `transfer_id_type_transfert` | `TYPE_TRANSFERT(id)` |

Les colonnes clés primaires et les auto-références sont exclues de la détection.

```mermaid
flowchart LR
    A["Source d'entrée"] --> B{"Format ?"}
    B -->|".sql"| C["Parseur SQL DDL
CREATE TABLE → Tables"]
    B -->|".db / .sqlite"| D["Connexion SQLite
sqlite_master → Tables"]
    B -->|".asi"| E["Décompression gzip
Parseur XML → MCD"]
    C --> F["TablesToMCD()
+ Heuristique FK implicites"]
    D --> F
    E --> G["MCDModel
prêt à éditer"]
    F --> G
```

### 6.2 Format .asi

Le format natif `.asi` est un **XML compressé en gzip** :

```xml
<?xml version="1.0"?>
<analyse>
  <about><release release="v2026.0801" /></about>
  <module id="merise">
    <dictionnaire>
      <information code="id_client" nom="id_client" type="INT" taille="0" utilise="true" />
    </dictionnaire>
    <mcd>
      <entite nom="CLIENT" x="360" y="56">
        <information code="id_client" />
        <information code="nom" />
      </entite>
      <association nom="commander" x="216" y="69" />
      <lien cardmin="0" cardmax="N" elem1="commander" elem2="CLIENT" />
    </mcd>
  </module>
</analyse>
```

---

## 7. Interface utilisateur

### 7.1 Disposition

```mermaid
flowchart TB
    subgraph Header["En-tête"]
        H["📐 AnalyseSI  ·  [📂 Importer] [💾 Sauvegarder] [📄 Nouveau] [MySQL ▼] [⚡ Générer] [❓]"]
    end
    subgraph Main["Corps"]
        direction LR
        subgraph Left["Panneau gauche (440px)"]
            Tabs["📐 Modèle ⎪ 📚 Dictionnaire ⎪ 📜 SQL"]
            Entites["🏛️ Entités\n🔍 Recherche…\n· Client  👁️\n· Commande  👁️"]
            Assoces["🔗 Associations\n· passe 👁️"]
            Liens["🔗 Liens\n· Client —(0,N)— passe\n· Commande —(1,1)— passe"]
        end
        subgraph Right["Canvas MCD"]
            Canvas["⛶ Zone de dessin interactive"]
        end
    end
    Header --> Main
    Left -->|Wails bindings| Right
```

### 7.2 Interactions canvas

| Action | Résultat |
|---|---|
| 🖱️ **Clic-glisser entité** | Déplacement |
| 🖱️ **Molette** | Scroll (pan vertical) |
| 🖱️ **Shift+Molette** | Scroll horizontal |
| 🖱️ **Ctrl+Molette** | Zoom avant/arrière |
| 🖱️ **Clic-glisser fond** | Pan libre |
| 👁️ **Bouton œil** | Recentre le canvas sur l'entité |

### 7.3 Recherche et filtrage

- Filtre en temps réel sur les entités (onglet Modèle)
- Filtre sur le dictionnaire (code, type, entité)
- Mise en surbrillance de l'entité recherchée sur le canvas (3 secondes)

### 7.4 Autocomplétion des attributs

- Le champ de saisie d'un attribut (entité ou association) propose une **autocomplétion** depuis le dictionnaire
- Seuls les attributs **libres** (non utilisés par une entité ou une association) sont proposés
- La sélection d'une suggestion remplit automatiquement le **code**, le **type** et la **taille** du formulaire

---

## 8. API Backend (mappage Wails)

Méthodes exposées par `App` au frontend JavaScript :

### CRUD

| Méthode | Paramètres | Retour |
|---|---|---|
| `GetEntities()` | — | JSON `[]EntityDTO` |
| `GetAssociations()` | — | JSON `[]AssociationDTO` |
| `GetLinks()` | — | JSON `[]LinkDTO` |
| `AddEntity(name)` | string | JSON |
| `DeleteEntity(name)` | string | JSON |
| `RenameEntity(old, new)` | string, string | JSON |
| `AddAttribute(entity, code, type, size, isID)` | string × 4 + bool | JSON |
| `DeleteAttribute(entity, code)` | string, string | JSON |
| `RenameAttribute(entity, oldCode, newCode)` | string, string, string | JSON |
| `AddAssociation(name)` | string | JSON |
| `DeleteAssociation(name)` | string | JSON |
| `RenameAssociation(old, new)` | string, string | JSON |
| `AddAssociationAttribute(assoc, code, type, size)` | string × 4 | JSON |
| `DeleteAssociationAttribute(assoc, code)` | string, string | JSON |
| `RenameAssociationAttribute(assoc, oldCode, newCode)` | string, string, string | JSON |
| `AddLink(entity, assoc, cardMin, cardMax)` | string × 4 | JSON |
| `DeleteLink(entity, assoc)` | string, string | JSON |
| `SetEntityPosition(entity, x, y)` | string, int, int | JSON |
| `IsDirty()` | — | bool |
| `MarkClean()` | — | — |
| `SetDirty()` | — | — |

> **Dictionnaire** : `DeleteAttribute`, `DeleteAssociationAttribute`, `DeleteEntity` et `DeleteAssociation` retirent automatiquement du dictionnaire les attributs supprimés qui ne sont plus utilisés par aucune entité ni association (`MCDModel.RemoveFromDictionaryIfUnused`). À l'inverse, `DeleteDictionaryEntry` supprime l'attribut du dictionnaire **et** de toutes les entités et associations qui l'utilisent (`MCDModel.RemoveDictionaryEntry`).

### Génération

| Méthode | Paramètres | Retour |
|---|---|---|
| `GenerateSQL(syntax)` | string | string (SQL) |

### Import/Export

| Méthode | Retour |
|---|---|
| `ImportASIFile()` | JSON (file dialog) |
| `ExportASIFile()` | JSON (file dialog) |
| `ImportSQLScript()` | JSON (file dialog) |
| `ImportSQLiteDB()` | JSON (file dialog) |
| `ImportFile()` | JSON (file dialog) |
| `GetVersion()` | string |
| `GetSchemaData()` | JSON |
| `GetDictionary()` | JSON `[]DictEntryDTO` |
| `AddDictionaryEntry(code, type, size)` | JSON |
| `DeleteDictionaryEntry(code)` | JSON (supprime aussi l'attribut des entités/associations qui l'utilisent) |
| `ClearModel()` | JSON |

---

## 9. Tests

### 9.1 Couverture

```mermaid
flowchart LR
    subgraph Coverage["Répartition des 81 tests"]
        direction TB
        M["internal/model · 27 tests\nModèle de données + dictionnaire"]
        P["internal/parser · 12 tests\nParseur .asi (cas d'erreur inclus)"]
        T["internal/transformer · 10 tests\nMCD → MPD"]
        S["internal/sqlgen · 8 tests\nGénération SQL"]
        SP["internal/sqlparser · 13 tests\nReverse SQL + FK implicites"]
        AO["internal/asioutil · 5 tests\nRound-trip .asi"]
        SB["internal/sqlitedb · 6 tests\nImport SQLite"]
    end
    
    M -->|"✓"| OK{"Tous verts"}
    P -->|"✓"| OK
    T -->|"✓"| OK
    S -->|"✓"| OK
    SP -->|"✓"| OK
    AO -->|"✓"| OK
    SB -->|"✓"| OK
```

Couverture globale : **≈ 93,8 %** des instructions (`go test ./internal/... -cover`).

### 9.2 Exécution

```bash
# Tous les tests
go test ./... -count=1

# Détail
go test ./... -v

# Un package
go test ./internal/sqlgen/ -v

# Un test spécifique
go test ./internal/sqlgen/ -run TestGenerateSQLMySQLSyntax -v
```

---

## 10. Guide du développeur

### 10.1 Ajouter une syntaxe SQL

Créer un fichier `mariadb.go` :

```go
package sqlgen

type MariaDBGen struct{}

func (MariaDBGen) Name() string { return "MariaDB" }

func (g MariaDBGen) TypesWithoutSize() map[string]bool {
    return map[string]bool{ "TEXT": true, "BLOB": true, /* ... */ }
}

func (g MariaDBGen) CreateTable(tbl *model.Table, mpd *model.MPDModel) string {
    noSize := g.TypesWithoutSize()
    // ... génération du CREATE TABLE
}

func (MariaDBGen) DropTable(tbl *model.Table) string {
    return fmt.Sprintf("DROP TABLE IF EXISTS %s ;", tbl.Name)
}

func (MariaDBGen) ForeignKeys(tbl *model.Table, mpd *model.MPDModel) string {
    // ... ALTER TABLE ... ADD CONSTRAINT ...
}
```

Enregistrer dans `sqlgen.go` :

```go
func init() {
    register(MySQLGen{})
    register(PostgreSQLGen{})
    register(OracleGen{})
    register(SQLiteGen{})
    register(MariaDBGen{})       // ← ajout
}
```

### 10.2 Build

```bash
# GUI (mode développement)
wails dev

# Binaire de production
wails build
./build/bin/analysesi

# CLI seulement
go run ./cmd/analysesi -input modele.asi -syntax MySQL
```

---

## 11. Versions

| Version | Date | Nouveautés |
|---|---|---|
| 2026.0729 | Juillet 2026 | Migration Go + GUI Wails |
| 2026.0801 | Août 2026 | Reverse engineering : détection des FK implicites `id_{table}` · nettoyage automatique du dictionnaire · tests renforcés (couverture globale ≈ 93 %) |

---

## 12. Licence

GNU General Public License v2.0 — Voir `docs/GPL.txt`.
