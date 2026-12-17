-- Synthetic rows for the disposable PostgreSQL 18 runner, after migration 2.
BEGIN;
SET LOCAL search_path = pvo, public;

CREATE FUNCTION pg_temp.fixture_id(n integer) RETURNS uuid LANGUAGE sql IMMUTABLE
RETURN ('20000000-0000-4000-8000-' || lpad(n::text, 12, '0'))::uuid;

INSERT INTO identity (id, kind, disposition)
SELECT pg_temp.fixture_id(n), kind, disposition FROM (VALUES
  (1, 'item', 'live'), (2, 'item', 'live'), (3, 'meaning', 'live'), (4, 'usage', 'live'),
  (5, 'form', 'live'), (6, 'form', 'live'), (7, 'source', 'live'), (8, 'occurrence', 'live'),
  (9, 'capture', 'live'), (10, 'media', 'live'), (11, 'fragment', 'live'),
  (12, 'relationship', 'live'), (13, 'item', 'erased')
) AS fixture(n, kind, disposition);

INSERT INTO knowledge_node (id, own_state)
SELECT pg_temp.fixture_id(n), 'active' FROM generate_series(1, 4) AS n;
INSERT INTO knowledge_item (id, language_id, canonical_form_id)
SELECT pg_temp.fixture_id(n), language.id, pg_temp.fixture_id(n + 4)
FROM language CROSS JOIN generate_series(1, 2) AS n WHERE language.code = 'en';
INSERT INTO form (id, item_id, text) VALUES
  (pg_temp.fixture_id(5), pg_temp.fixture_id(1), U&'Synthetic caf\00E9'),
  (pg_temp.fixture_id(6), pg_temp.fixture_id(2), U&'Synthetic caf\00E9');
INSERT INTO semantic_context VALUES (pg_temp.fixture_id(3)), (pg_temp.fixture_id(4));
INSERT INTO meaning (id, item_id, definition, pos) VALUES
  (pg_temp.fixture_id(3), pg_temp.fixture_id(1), 'Synthetic meaning fixture.', 'noun');
INSERT INTO usage (id, meaning_id, description) VALUES
  (pg_temp.fixture_id(4), pg_temp.fixture_id(3), 'Synthetic usage fixture.');
INSERT INTO classification_assignment (context_id, dimension_id, state)
SELECT pg_temp.fixture_id(3), id, 'explicit' FROM classification_dimension WHERE code = 'tone';
INSERT INTO assignment_value (context_id, value_id)
SELECT pg_temp.fixture_id(3), v.id FROM classification_value v
JOIN classification_dimension d ON d.id = v.dimension_id WHERE d.code = 'tone' AND v.label = 'Neutral';
INSERT INTO source (id, title) VALUES (pg_temp.fixture_id(7), 'Synthetic source');
INSERT INTO source_occurrence (id, source_id, endpoint_id, original_text)
VALUES (pg_temp.fixture_id(8), pg_temp.fixture_id(7), pg_temp.fixture_id(3), 'Synthetic occurrence.');
INSERT INTO capture_record (id, item_id, occurrence_id, original_text, captured_at)
VALUES (pg_temp.fixture_id(9), pg_temp.fixture_id(1), pg_temp.fixture_id(8), E'Synthetic\ncapture.', '2026-01-01 00:00:00+00');
INSERT INTO media_reference (id, capture_id, media_kind, locator)
VALUES (pg_temp.fixture_id(10), pg_temp.fixture_id(9), 'audio', 'fixture-only');
INSERT INTO example_fragment (id, context_id, occurrence_id, text)
VALUES (pg_temp.fixture_id(11), pg_temp.fixture_id(4), pg_temp.fixture_id(8), 'Synthetic fragment.');
INSERT INTO linguistic_relationship (id, type_id, source_id, target_id)
SELECT pg_temp.fixture_id(12), id, pg_temp.fixture_id(1), pg_temp.fixture_id(2)
FROM relationship_type WHERE code = 'contains';

INSERT INTO change_set VALUES (pg_temp.fixture_id(50), 'synthetic_fixture', '2026-01-01 00:00:00+00');
INSERT INTO revision (id, subject_id, change_set_id, recorded_at, retention)
SELECT pg_temp.fixture_id(100 + n), pg_temp.fixture_id(n), pg_temp.fixture_id(50),
       '2026-01-01 00:00:00+00', CASE WHEN n = 5 THEN 'complete' ELSE 'marker' END
FROM (VALUES (1), (2), (3), (4), (5), (6), (7), (8), (12)) AS subjects(n);
INSERT INTO revision (id, subject_id, predecessor_id, change_set_id, recorded_at, retention)
VALUES (pg_temp.fixture_id(203), pg_temp.fixture_id(3), pg_temp.fixture_id(103),
        pg_temp.fixture_id(50), '2026-01-01 00:01:00+00', 'marker');
INSERT INTO revision_head (subject_id, revision_id)
SELECT subject_id, id FROM revision WHERE change_set_id = pg_temp.fixture_id(50) AND id <> pg_temp.fixture_id(103);
INSERT INTO revision_component (revision_id, component_key, component_kind, component_state, retained_value)
VALUES (pg_temp.fixture_id(105), 'owner', 'form.owner.v1', 'retained',
        jsonb_build_object('version', 1, 'itemId', pg_temp.fixture_id(1))),
       (pg_temp.fixture_id(105), 'text', 'form.text.v1', 'retained',
        jsonb_build_object('version', 1, 'text', U&'Synthetic caf\00E9'));
INSERT INTO revision_component_origin VALUES
  (pg_temp.fixture_id(105), 'owner', pg_temp.fixture_id(1)),
  (pg_temp.fixture_id(105), 'text', pg_temp.fixture_id(1)),
  (pg_temp.fixture_id(105), 'text', pg_temp.fixture_id(5));
INSERT INTO live_content_origin VALUES
  (pg_temp.fixture_id(5), 'owner', pg_temp.fixture_id(1)),
  (pg_temp.fixture_id(5), 'text', pg_temp.fixture_id(1)),
  (pg_temp.fixture_id(5), 'text', pg_temp.fixture_id(5));

SET CONSTRAINTS ALL IMMEDIATE;
COMMIT;
