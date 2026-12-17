-- +goose Up
-- PVO PD v0.9. PostgreSQL 18 candidate. Fresh isolated database ONLY.
-- Run via psql -X -v ON_ERROR_STOP=1 -f 001_schema.sql
-- Structural constraints only; service validation is mandatory before commits.
CREATE SCHEMA pvo;
REVOKE ALL ON SCHEMA pvo FROM PUBLIC;
SET LOCAL search_path = pvo, public;
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE TABLE identity (
 id uuid PRIMARY KEY,
 kind text NOT NULL CHECK (kind IN ('item','meaning','usage','form','capture','value','relationship','fragment','source','occurrence','media')),
 disposition text NOT NULL CHECK (disposition IN ('live','retired','merged','erased'))
);
CREATE TABLE language (id uuid PRIMARY KEY, code text NOT NULL UNIQUE, label text NOT NULL CHECK (btrim(label) <> ''));
CREATE TABLE knowledge_type (id uuid PRIMARY KEY, code text NOT NULL UNIQUE, label text NOT NULL, definition text NOT NULL);
CREATE TABLE knowledge_node (
 id uuid PRIMARY KEY REFERENCES identity(id),
 own_state text NOT NULL CHECK (own_state IN ('active','archived','soft_deleted')),
 prior_state text CHECK (prior_state IN ('active','archived')),
 CHECK ((own_state = 'soft_deleted') = (prior_state IS NOT NULL))
);
CREATE TABLE knowledge_item (
 id uuid PRIMARY KEY REFERENCES knowledge_node(id),
 language_id uuid NOT NULL REFERENCES language(id), canonical_form_id uuid NOT NULL,
 notes text
);
CREATE TABLE semantic_context (id uuid PRIMARY KEY REFERENCES knowledge_node(id));
CREATE TABLE meaning (
 id uuid PRIMARY KEY REFERENCES knowledge_node(id),
 FOREIGN KEY (id) REFERENCES semantic_context(id),
 item_id uuid NOT NULL REFERENCES knowledge_item(id),
 definition text NOT NULL CHECK (btrim(definition) <> ''),
 pos text CHECK (pos IN ('noun','verb','adjective','adverb','pronoun','determiner','article','preposition','conjunction','interjection','numeral','particle','auxiliary','modal','other')),
 notes text
);
CREATE TABLE usage (
 id uuid PRIMARY KEY REFERENCES knowledge_node(id),
 FOREIGN KEY (id) REFERENCES semantic_context(id),
 meaning_id uuid NOT NULL REFERENCES meaning(id),
 description text NOT NULL CHECK (btrim(description) <> ''), notes text
);
CREATE TABLE form (
 id uuid PRIMARY KEY REFERENCES identity(id), item_id uuid NOT NULL REFERENCES knowledge_item(id),
 text text NOT NULL CHECK (btrim(text) <> ''), UNIQUE (item_id,id)
);
ALTER TABLE knowledge_item ADD CONSTRAINT canonical_same_owner FOREIGN KEY (id,canonical_form_id)
 REFERENCES form(item_id,id) DEFERRABLE INITIALLY DEFERRED;
CREATE TABLE item_type (
 item_id uuid NOT NULL REFERENCES knowledge_item(id), type_id uuid NOT NULL REFERENCES knowledge_type(id), PRIMARY KEY(item_id,type_id)
);
CREATE TABLE classification_dimension (
 id uuid PRIMARY KEY, code text NOT NULL UNIQUE, label text NOT NULL,
 max_values integer CHECK (max_values IS NULL OR max_values > 0), usage_inherits boolean NOT NULL,
 vocabulary_policy text NOT NULL CHECK (vocabulary_policy IN ('fixed','extensible','user_managed'))
);
CREATE TABLE classification_value (
 id uuid PRIMARY KEY REFERENCES identity(id), dimension_id uuid NOT NULL REFERENCES classification_dimension(id),
 label text NOT NULL CHECK (btrim(label) <> '' AND char_length(label) <= 128), definition text,
 origin text NOT NULL CHECK (origin IN ('system','custom')),
 status text NOT NULL CHECK (status IN ('active','archived','inactive')),
 CHECK (status <> 'active' OR (definition IS NOT NULL AND btrim(definition) <> ''))
);
-- Database comparison is a secondary uniqueness guard; canonical labels must be NFC and whitespace-normalized by the service.
CREATE UNIQUE INDEX cv_label_unique ON classification_value (dimension_id, lower(label));
CREATE TABLE dialect_language (
 value_id uuid NOT NULL REFERENCES classification_value(id), language_id uuid NOT NULL REFERENCES language(id), PRIMARY KEY(value_id,language_id)
);
CREATE TABLE classification_assignment (
 context_id uuid NOT NULL REFERENCES semantic_context(id), dimension_id uuid NOT NULL REFERENCES classification_dimension(id),
 state text NOT NULL CHECK (state IN ('inherited','explicit','unspecified')), PRIMARY KEY(context_id,dimension_id)
);
CREATE TABLE assignment_value (
 context_id uuid NOT NULL REFERENCES semantic_context(id), value_id uuid NOT NULL REFERENCES classification_value(id), PRIMARY KEY(context_id,value_id)
);
CREATE TABLE relationship_type (
 id uuid PRIMARY KEY, code text NOT NULL UNIQUE, label text NOT NULL,
 direction text NOT NULL CHECK (direction IN ('directed','symmetric')), inverse_label text, cycle_family text,
 CHECK (direction <> 'symmetric' OR cycle_family IS NULL)
);
CREATE TABLE linguistic_relationship (
 id uuid PRIMARY KEY REFERENCES identity(id), type_id uuid NOT NULL REFERENCES relationship_type(id),
 source_id uuid NOT NULL REFERENCES knowledge_node(id), target_id uuid NOT NULL REFERENCES knowledge_node(id),
 explanation text, review_needed boolean NOT NULL DEFAULT false,
 CHECK (source_id <> target_id), UNIQUE(type_id,source_id,target_id)
);
CREATE TABLE source (
 id uuid PRIMARY KEY REFERENCES identity(id), title text NOT NULL CHECK (btrim(title) <> ''), source_kind text, locator text, notes text
);
CREATE TABLE source_occurrence (
 id uuid PRIMARY KEY REFERENCES identity(id), source_id uuid NOT NULL REFERENCES source(id), endpoint_id uuid NOT NULL REFERENCES knowledge_node(id),
 locator text, context_text text, original_text text
);
CREATE TABLE capture_record (
 id uuid PRIMARY KEY REFERENCES identity(id), item_id uuid NOT NULL REFERENCES knowledge_item(id),
 occurrence_id uuid REFERENCES source_occurrence(id), original_text text NOT NULL, captured_at timestamptz
);
CREATE TABLE example_fragment (
 id uuid PRIMARY KEY REFERENCES identity(id), context_id uuid NOT NULL REFERENCES semantic_context(id), occurrence_id uuid REFERENCES source_occurrence(id),
 text text NOT NULL CHECK (btrim(text) <> '')
);
CREATE TABLE media_reference (
 id uuid PRIMARY KEY REFERENCES identity(id), capture_id uuid REFERENCES capture_record(id), occurrence_id uuid REFERENCES source_occurrence(id),
 media_kind text NOT NULL, locator text NOT NULL CHECK (btrim(locator) <> ''), notes text,
 CHECK (num_nonnulls(capture_id,occurrence_id) = 1)
);
CREATE TABLE change_set (
 id uuid PRIMARY KEY, operation_kind text NOT NULL, committed_at timestamptz NOT NULL
);
CREATE TABLE revision (
 id uuid PRIMARY KEY, subject_id uuid NOT NULL REFERENCES identity(id), predecessor_id uuid,
 change_set_id uuid NOT NULL REFERENCES change_set(id), recorded_at timestamptz NOT NULL,
 retention text NOT NULL CHECK (retention IN ('complete','partial','marker')),
 UNIQUE(subject_id,id), CHECK (predecessor_id IS NULL OR predecessor_id <> id),
 FOREIGN KEY(subject_id,predecessor_id) REFERENCES revision(subject_id,id) DEFERRABLE INITIALLY DEFERRED
);
CREATE TABLE revision_head (
 subject_id uuid PRIMARY KEY REFERENCES identity(id), revision_id uuid NOT NULL UNIQUE,
 FOREIGN KEY(subject_id,revision_id) REFERENCES revision(subject_id,id) DEFERRABLE INITIALLY DEFERRED
);
CREATE TABLE revision_component (
 revision_id uuid NOT NULL REFERENCES revision(id), component_key text NOT NULL CHECK (char_length(component_key) BETWEEN 1 AND 256),
 component_kind text NOT NULL, component_state text NOT NULL CHECK (component_state IN ('retained','redacted')),
 retained_value jsonb, PRIMARY KEY(revision_id,component_key),
 CHECK ((component_state = 'retained') = (retained_value IS NOT NULL))
);
CREATE TABLE revision_component_origin (
 revision_id uuid NOT NULL, component_key text NOT NULL CHECK (char_length(component_key) BETWEEN 1 AND 256), origin_id uuid NOT NULL REFERENCES identity(id),
 PRIMARY KEY(revision_id,component_key,origin_id),
 FOREIGN KEY(revision_id,component_key) REFERENCES revision_component(revision_id,component_key)
);
CREATE TABLE live_content_origin (
 container_id uuid NOT NULL REFERENCES identity(id), component_key text NOT NULL CHECK (char_length(component_key) BETWEEN 1 AND 256), origin_id uuid NOT NULL REFERENCES identity(id), PRIMARY KEY(container_id,component_key,origin_id)
);
CREATE TABLE identity_redirect (
 retired_id uuid PRIMARY KEY REFERENCES identity(id), successor_id uuid NOT NULL REFERENCES identity(id), CHECK (retired_id <> successor_id)
);
-- Identity reservation is never deleted or reclassified; disposition transitions validated by the service.
-- +goose StatementBegin
CREATE FUNCTION guard_identity() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP = 'DELETE' THEN RAISE EXCEPTION 'Identity reservations are permanent'; END IF;
 IF OLD.id <> NEW.id OR OLD.kind <> NEW.kind OR (OLD.disposition = 'erased' AND NEW.disposition <> 'erased') THEN
  RAISE EXCEPTION 'Identity mutation or resurrection forbidden';
 END IF;
 RETURN NEW;
END; $$;
-- +goose StatementEnd
CREATE TRIGGER identity_guard BEFORE UPDATE OR DELETE ON identity FOR EACH ROW EXECUTE FUNCTION guard_identity();
-- Initial indexes. No unique constraint on form text.
CREATE INDEX item_language ON knowledge_item(language_id);
CREATE INDEX form_exact ON form USING hash (text COLLATE "C");
CREATE INDEX form_folded_exact ON form USING hash (lower(text));
CREATE INDEX form_folded_prefix ON form (left(lower(text), 256) text_pattern_ops);
CREATE INDEX form_trgm ON form USING gin (lower(text) gin_trgm_ops);
CREATE INDEX meaning_owner ON meaning(item_id);
CREATE INDEX usage_owner ON usage(meaning_id);
CREATE INDEX item_type_reverse ON item_type(type_id,item_id);
CREATE INDEX dialect_language_reverse ON dialect_language(language_id,value_id);
CREATE INDEX assignment_value_reverse ON assignment_value(value_id,context_id);
CREATE INDEX edge_source ON linguistic_relationship(source_id,type_id,target_id);
CREATE INDEX edge_target ON linguistic_relationship(target_id,type_id,source_id);
CREATE INDEX occurrence_source ON source_occurrence(source_id);
CREATE INDEX occurrence_endpoint ON source_occurrence(endpoint_id);
CREATE INDEX capture_owner ON capture_record(item_id);
CREATE INDEX capture_occurrence ON capture_record(occurrence_id);
CREATE INDEX fragment_owner ON example_fragment(context_id);
CREATE INDEX fragment_occurrence ON example_fragment(occurrence_id);
CREATE INDEX media_capture ON media_reference(capture_id);
CREATE INDEX media_occurrence ON media_reference(occurrence_id);
CREATE INDEX revision_subject_time ON revision(subject_id,recorded_at DESC,id DESC);
CREATE INDEX revision_change_set ON revision(change_set_id);
CREATE INDEX revision_predecessor ON revision(predecessor_id);
CREATE INDEX revision_origin_reverse ON revision_component_origin(origin_id,revision_id,component_key);
CREATE INDEX live_origin_reverse ON live_content_origin(origin_id,container_id,component_key);
CREATE INDEX redirect_successor ON identity_redirect(successor_id);
-- Derived read views; no materialized linguistic cache at MVP start.
CREATE VIEW context_owner AS
 SELECT id AS context_id, item_id, NULL::uuid AS parent_meaning_id FROM meaning
 UNION ALL SELECT u.id, m.item_id, m.id FROM usage u JOIN meaning m ON m.id=u.meaning_id;
CREATE VIEW node_visibility AS
 SELECT k.id, k.id AS item_id, n.own_state AS effective_state FROM knowledge_item k JOIN knowledge_node n ON n.id=k.id
 UNION ALL SELECT m.id,m.item_id, CASE WHEN ni.own_state='soft_deleted' OR nm.own_state='soft_deleted' THEN 'soft_deleted' WHEN ni.own_state='archived' OR nm.own_state='archived' THEN 'archived' ELSE 'active' END
 FROM meaning m JOIN knowledge_node nm ON nm.id=m.id JOIN knowledge_node ni ON ni.id=m.item_id
 UNION ALL SELECT u.id,m.item_id,CASE WHEN 'soft_deleted' IN (ni.own_state,nm.own_state,nu.own_state) THEN 'soft_deleted' WHEN 'archived' IN (ni.own_state,nm.own_state,nu.own_state) THEN 'archived' ELSE 'active' END
 FROM usage u JOIN meaning m ON m.id=u.meaning_id JOIN knowledge_node nu ON nu.id=u.id JOIN knowledge_node nm ON nm.id=m.id JOIN knowledge_node ni ON ni.id=m.item_id;
CREATE VIEW effective_assignment AS
 SELECT o.context_id,d.id AS dimension_id,COALESCE(a.state,CASE WHEN o.parent_meaning_id IS NOT NULL AND d.usage_inherits THEN 'inherited' ELSE 'unspecified' END) AS state,
 CASE WHEN COALESCE(a.state,CASE WHEN o.parent_meaning_id IS NOT NULL AND d.usage_inherits THEN 'inherited' ELSE 'unspecified' END)='inherited' THEN o.parent_meaning_id ELSE o.context_id END AS value_context_id
 FROM context_owner o CROSS JOIN classification_dimension d LEFT JOIN classification_assignment a ON a.context_id=o.context_id AND a.dimension_id=d.id;
CREATE VIEW effective_value AS
 SELECT e.context_id,e.dimension_id,v.id AS value_id FROM effective_assignment e
 JOIN classification_assignment owner_assignment ON owner_assignment.context_id=e.value_context_id AND owner_assignment.dimension_id=e.dimension_id AND owner_assignment.state='explicit'
 JOIN assignment_value av ON av.context_id=e.value_context_id JOIN classification_value v ON v.id=av.value_id AND v.dimension_id=e.dimension_id
 WHERE e.state IN ('explicit','inherited');
