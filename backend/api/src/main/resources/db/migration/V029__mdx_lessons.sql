-- Lessons are written in restricted MDX with a versioned component catalog.
CREATE TABLE mdx_catalog_versions (
  version integer PRIMARY KEY CHECK (version > 0),
  catalog jsonb NOT NULL,
  status text NOT NULL CHECK (status IN ('draft', 'active', 'retired')),
  created_by text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT current_timestamp,
  activated_at timestamptz,
  CONSTRAINT mdx_catalog_versions_catalog_check CHECK (
    jsonb_typeof(catalog) = 'object' AND catalog -> 'version' = to_jsonb(version)),
  CONSTRAINT mdx_catalog_versions_activation_check CHECK ((status = 'draft') = (activated_at IS NULL))
);
CREATE UNIQUE INDEX mdx_catalog_versions_active_unique ON mdx_catalog_versions (status) WHERE status = 'active';

-- Lessons keep the version they were written with, so an activated catalog
-- never changes: a new version replaces it.
CREATE FUNCTION protect_mdx_catalog_version() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.status <> 'draft' AND (NEW.version, NEW.catalog, NEW.status = 'draft')
    IS DISTINCT FROM (OLD.version, OLD.catalog, false) THEN
    RAISE EXCEPTION 'mdx catalog version % is immutable', OLD.version;
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER mdx_catalog_version_immutable BEFORE UPDATE ON mdx_catalog_versions
  FOR EACH ROW EXECUTE FUNCTION protect_mdx_catalog_version();

-- Same document as backend/workers/internal/domain/course/testdata/mdx/catalog.v1.json (checked by a test).
INSERT INTO mdx_catalog_versions (version, status, created_by, activated_at, catalog)
VALUES (1, 'active', 'migration', current_timestamp, $catalog$
{
  "version": 1,
  "maxChars": 40000,
  "maxComponents": 30,
  "maxDepth": 3,
  "codeLanguages": ["bash", "terminal", "go", "java", "python", "javascript", "typescript", "json", "yaml", "sql", "dockerfile", "hcl", "text", "mermaid"],
  "components": [
    {
      "name": "Callout",
      "guidance": "Encadré court pour une information, un conseil, une mise en garde ou un danger réel. N'en abuse pas : un par section au plus.",
      "example": "<Callout type=\"warning\" title=\"Sauvegarde d'abord\">\n\nCette commande écrase le fichier de destination sans confirmation.\n\n</Callout>",
      "attrs": [
        { "name": "type", "required": true, "values": ["info", "tip", "warning", "danger"] },
        { "name": "title", "required": false, "maxLen": 80 }
      ],
      "content": "markdown"
    },
    {
      "name": "Steps",
      "guidance": "Procédure pas à pas ou mini-lab guidé, quand l'ordre compte. Contient seulement des Step.",
      "example": "<Steps>\n\n<Step title=\"Créer le dossier\">\n\n```bash\nmkdir demo\n```\n\n</Step>\n\n<Step title=\"Entrer dans le dossier\">\n\n```bash\ncd demo\n```\n\n</Step>\n\n</Steps>",
      "attrs": [],
      "children": ["Step"],
      "minChildren": 2,
      "maxChildren": 10,
      "content": "components"
    },
    {
      "name": "Step",
      "guidance": "Une étape de Steps. Son titre est une action à l'infinitif.",
      "attrs": [{ "name": "title", "required": true, "maxLen": 80 }],
      "parents": ["Steps"],
      "children": ["Callout", "Reveal"],
      "content": "markdown"
    },
    {
      "name": "Tabs",
      "guidance": "Variantes équivalentes d'une même action, par exemple selon le système ou l'outil. Contient seulement des Tab.",
      "example": "<Tabs>\n\n<Tab label=\"Linux\">\n\n```bash\nsudo apt install jq\n```\n\n</Tab>\n\n<Tab label=\"macOS\">\n\n```bash\nbrew install jq\n```\n\n</Tab>\n\n</Tabs>",
      "attrs": [],
      "children": ["Tab"],
      "minChildren": 2,
      "maxChildren": 5,
      "content": "components"
    },
    {
      "name": "Tab",
      "guidance": "Une variante de Tabs, nommée par un libellé court.",
      "attrs": [{ "name": "label", "required": true, "maxLen": 30 }],
      "parents": ["Tabs"],
      "children": ["Callout", "Reveal"],
      "content": "markdown"
    },
    {
      "name": "Reveal",
      "guidance": "Contenu masqué que l'apprenant ouvre lui-même : un indice, un détail avancé ou une solution.",
      "example": "<Reveal title=\"Voir l'indice\">\n\nL'option `-r` rend la commande récursive.\n\n</Reveal>",
      "attrs": [{ "name": "title", "required": true, "maxLen": 80 }],
      "content": "markdown"
    },
    {
      "name": "CheckPoint",
      "guidance": "Question de réflexion non notée, après une notion importante. Le contenu est la réponse, sans aucun composant.",
      "example": "<CheckPoint question=\"Pourquoi le script échoue-t-il sans droit d'exécution ?\">\n\nLe noyau refuse de lancer un fichier qui n'a pas le droit `x`.\n\n</CheckPoint>",
      "attrs": [{ "name": "question", "required": true, "maxLen": 200 }],
      "content": "markdown"
    },
    {
      "name": "Exercise",
      "guidance": "Mini-exercice pratique non noté. Écris l'énoncé, puis exactement un Reveal avec la solution.",
      "example": "<Exercise title=\"Compter les erreurs\" level=\"easy\">\n\nCompte les lignes qui contiennent `ERROR` dans `app.log`.\n\n<Reveal title=\"Voir la solution\">\n\n```bash\ngrep -c ERROR app.log\n```\n\n</Reveal>\n\n</Exercise>",
      "attrs": [
        { "name": "title", "required": true, "maxLen": 80 },
        { "name": "level", "required": true, "values": ["easy", "medium", "hard"] }
      ],
      "children": ["Reveal"],
      "minChildren": 1,
      "maxChildren": 1,
      "maxPerDoc": 2,
      "content": "markdown"
    },
    {
      "name": "DoDont",
      "guidance": "Bonne et mauvaise pratique côte à côte. Contient exactement un Do et un Dont.",
      "example": "<DoDont>\n\n<Do>\n\nLis le mot de passe dans une variable d'environnement.\n\n</Do>\n\n<Dont>\n\nÉcris le mot de passe dans le dépôt Git.\n\n</Dont>\n\n</DoDont>",
      "attrs": [],
      "children": ["Do", "Dont"],
      "minChildren": 2,
      "maxChildren": 2,
      "uniqueChildren": true,
      "content": "components"
    },
    {
      "name": "Do",
      "guidance": "La bonne pratique d'un DoDont.",
      "attrs": [],
      "parents": ["DoDont"],
      "content": "markdown"
    },
    {
      "name": "Dont",
      "guidance": "La pratique à éviter d'un DoDont.",
      "attrs": [],
      "parents": ["DoDont"],
      "content": "markdown"
    },
    {
      "name": "ProsCons",
      "guidance": "Avantages et limites d'un choix technique. Contient exactement un Pros et un Cons.",
      "example": "<ProsCons title=\"Une base managée\">\n\n<Pros>\n\n- Sauvegardes automatiques\n- Mises à jour gérées\n\n</Pros>\n\n<Cons>\n\n- Coût plus élevé\n- Moins de réglages accessibles\n\n</Cons>\n\n</ProsCons>",
      "attrs": [{ "name": "title", "required": false, "maxLen": 80 }],
      "children": ["Pros", "Cons"],
      "minChildren": 2,
      "maxChildren": 2,
      "uniqueChildren": true,
      "content": "components"
    },
    {
      "name": "Pros",
      "guidance": "Les avantages d'un ProsCons, seulement sous forme de liste.",
      "attrs": [],
      "parents": ["ProsCons"],
      "content": "list"
    },
    {
      "name": "Cons",
      "guidance": "Les limites d'un ProsCons, seulement sous forme de liste.",
      "attrs": [],
      "parents": ["ProsCons"],
      "content": "list"
    },
    {
      "name": "FileTree",
      "guidance": "Arborescence d'un projet : une seule liste imbriquée. Un nom terminé par / est un dossier, le texte après « — » est un commentaire. Ni code en ligne ni lien.",
      "example": "<FileTree>\n\n- cmd/\n  - api/\n    - main.go — point d'entrée\n- go.mod\n\n</FileTree>",
      "attrs": [],
      "content": "tree"
    },
    {
      "name": "Definition",
      "guidance": "Terme clé de la leçon et sa définition en un paragraphe court.",
      "example": "<Definition term=\"Idempotence\">\n\nPropriété d'une opération qui donne le même résultat, qu'elle soit exécutée une ou plusieurs fois.\n\n</Definition>",
      "attrs": [{ "name": "term", "required": true, "maxLen": 60 }],
      "content": "paragraph"
    },
    {
      "name": "Flashcards",
      "guidance": "Paquet de cartes mémoire pour réviser, en fin de leçon. Contient seulement des Flashcard.",
      "example": "<Flashcards>\n\n<Flashcard front=\"Que fait chmod +x ?\">\n\nElle ajoute le droit d'exécution au fichier.\n\n</Flashcard>\n\n<Flashcard front=\"Que contient $? ?\">\n\nLe code de retour de la dernière commande.\n\n</Flashcard>\n\n</Flashcards>",
      "attrs": [],
      "children": ["Flashcard"],
      "minChildren": 2,
      "maxChildren": 8,
      "maxPerDoc": 1,
      "content": "components"
    },
    {
      "name": "Flashcard",
      "guidance": "Une carte de Flashcards : la question au recto, la réponse au verso en un paragraphe court.",
      "attrs": [{ "name": "front", "required": true, "maxLen": 80 }],
      "parents": ["Flashcards"],
      "content": "paragraph"
    }
  ]
}
$catalog$);

-- Frozen when the learner confirms the brief, then copied to the course.
ALTER TABLE generation_requests
  ADD COLUMN mdx_catalog_version integer REFERENCES mdx_catalog_versions (version),
  ADD CONSTRAINT generation_requests_catalog_check
    CHECK (confirmed_brief IS NULL OR mdx_catalog_version IS NOT NULL);
ALTER TABLE courses
  ADD COLUMN mdx_catalog_version integer NOT NULL REFERENCES mdx_catalog_versions (version);

ALTER TABLE lessons RENAME COLUMN content_markdown TO content_mdx;
ALTER TABLE lessons RENAME COLUMN estimated_duration_minutes TO estimated_minutes;
ALTER TABLE lessons
  ADD COLUMN mdx_components_version integer NOT NULL REFERENCES mdx_catalog_versions (version),
  ADD COLUMN key_takeaways jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(key_takeaways) = 'array');

-- A complete course has every lesson and every quiz.
DROP VIEW course_content_states;
DROP FUNCTION lesson_has_content(uuid, text);
CREATE FUNCTION lesson_has_content(content_mdx text) RETURNS boolean
LANGUAGE sql IMMUTABLE AS $$
  SELECT COALESCE(btrim(content_mdx), '') <> ''
$$;
CREATE VIEW course_content_states AS
SELECT c.id AS course_id,
  EXISTS (SELECT 1 FROM quizzes q WHERE q.course_id = c.id AND q.scope = 'course')
  AND NOT EXISTS (
    SELECT 1 FROM modules m WHERE m.course_id = c.id AND (
      NOT EXISTS (SELECT 1 FROM quizzes q WHERE q.module_id = m.id)
      OR NOT EXISTS (SELECT 1 FROM lessons l WHERE l.module_id = m.id)
      OR EXISTS (SELECT 1 FROM lessons l WHERE l.module_id = m.id AND NOT lesson_has_content(l.content_mdx)))
  ) AS content_complete
FROM courses c;
