-- Each expected error rolls back its own subtransaction. Run only on the synthetic fixture.
BEGIN;
SET LOCAL search_path = pvo, public;

CREATE FUNCTION pg_temp.fixture_id(n integer) RETURNS uuid LANGUAGE sql IMMUTABLE
RETURN ('20000000-0000-4000-8000-' || lpad(n::text, 12, '0'))::uuid;

CREATE FUNCTION pg_temp.expect_constraint(test text, statement text, expected_state text, expected_constraint text DEFAULT NULL)
RETURNS text LANGUAGE plpgsql AS $$
DECLARE actual_constraint text;
BEGIN
  BEGIN
    EXECUTE statement;
    SET CONSTRAINTS ALL IMMEDIATE;
  EXCEPTION WHEN OTHERS THEN
    GET STACKED DIAGNOSTICS actual_constraint = CONSTRAINT_NAME;
    IF SQLSTATE <> expected_state OR (expected_constraint IS NOT NULL AND actual_constraint <> expected_constraint) THEN
      RAISE EXCEPTION '% failed with SQLSTATE % (%), expected % (%)', test, SQLSTATE, actual_constraint,
        expected_state, expected_constraint;
    END IF;
    RETURN test || ' rejected (' || expected_state || ')';
  END;
  RAISE EXCEPTION '% unexpectedly succeeded', test;
END;
$$;

SELECT pg_temp.expect_constraint('duplicate primary key',
  $sql$INSERT INTO identity VALUES (pg_temp.fixture_id(1), 'item', 'live')$sql$, '23505', 'identity_pkey');
SELECT pg_temp.expect_constraint('missing item parent',
  $sql$UPDATE meaning SET item_id = pg_temp.fixture_id(999) WHERE id = pg_temp.fixture_id(3)$sql$, '23503');
SELECT pg_temp.expect_constraint('missing canonical form',
  $sql$UPDATE knowledge_item SET canonical_form_id = pg_temp.fixture_id(999) WHERE id = pg_temp.fixture_id(1)$sql$,
  '23503', 'canonical_same_owner');
SELECT pg_temp.expect_constraint('canonical form belongs to another item',
  $sql$UPDATE knowledge_item SET canonical_form_id = pg_temp.fixture_id(6) WHERE id = pg_temp.fixture_id(1)$sql$,
  '23503', 'canonical_same_owner');
SELECT pg_temp.expect_constraint('blank usage description',
  $sql$UPDATE usage SET description = ' ' WHERE id = pg_temp.fixture_id(4)$sql$, '23514');
SELECT pg_temp.expect_constraint('soft deletion without prior state',
  $sql$UPDATE knowledge_node SET own_state = 'soft_deleted' WHERE id = pg_temp.fixture_id(1)$sql$, '23514');
SELECT pg_temp.expect_constraint('case-insensitive classification label collision',
  $sql$UPDATE classification_value SET label = 'nEuTrAl' WHERE label = 'Informal'$sql$, '23505', 'cv_label_unique');
SELECT pg_temp.expect_constraint('active classification with missing definition',
  $sql$UPDATE classification_value SET definition = NULL WHERE label = 'Informal'$sql$, '23514');
SELECT pg_temp.expect_constraint('duplicate assignment value',
  $sql$INSERT INTO assignment_value SELECT * FROM assignment_value WHERE context_id = pg_temp.fixture_id(3)$sql$,
  '23505', 'assignment_value_pkey');
SELECT pg_temp.expect_constraint('self-directed relationship',
  $sql$UPDATE linguistic_relationship SET target_id = source_id WHERE id = pg_temp.fixture_id(12)$sql$, '23514');
SELECT pg_temp.expect_constraint('media with neither owner',
  $sql$UPDATE media_reference SET capture_id = NULL WHERE id = pg_temp.fixture_id(10)$sql$, '23514');
SELECT pg_temp.expect_constraint('media with two owners',
  $sql$UPDATE media_reference SET occurrence_id = pg_temp.fixture_id(8) WHERE id = pg_temp.fixture_id(10)$sql$, '23514');
SELECT pg_temp.expect_constraint('revision predecessor from another subject',
  $sql$UPDATE revision SET predecessor_id = pg_temp.fixture_id(102) WHERE id = pg_temp.fixture_id(203)$sql$, '23503');
-- An additional valid revision avoids conflating the composite FK with uniqueness of revision_id.
INSERT INTO revision (id, subject_id, change_set_id, recorded_at, retention)
VALUES (pg_temp.fixture_id(204), pg_temp.fixture_id(2), pg_temp.fixture_id(50), '2026-01-01 00:02:00+00', 'marker');
SELECT pg_temp.expect_constraint('revision head from another subject',
  $sql$UPDATE revision_head SET revision_id = pg_temp.fixture_id(204) WHERE subject_id = pg_temp.fixture_id(1)$sql$, '23503');
SELECT pg_temp.expect_constraint('redacted component retains a payload',
  $sql$UPDATE revision_component SET component_state = 'redacted' WHERE revision_id = pg_temp.fixture_id(105)$sql$, '23514');
SELECT pg_temp.expect_constraint('lineage points to a missing component',
  $sql$INSERT INTO revision_component_origin VALUES (pg_temp.fixture_id(105), 'missing', pg_temp.fixture_id(1))$sql$, '23503');
SELECT pg_temp.expect_constraint('identity reservation deletion',
  $sql$DELETE FROM identity WHERE id = pg_temp.fixture_id(13)$sql$, 'P0001');
SELECT pg_temp.expect_constraint('erased identity resurrection',
  $sql$UPDATE identity SET disposition = 'live' WHERE id = pg_temp.fixture_id(13)$sql$, 'P0001');
SELECT pg_temp.expect_constraint('second owner account',
  $sql$INSERT INTO pvo_ops.owner_account (id, username, password_hash) VALUES (pg_temp.fixture_id(32), 'second-owner-fixture', 'invalid')$sql$, '23505');
SELECT pg_temp.expect_constraint('short session token hash',
  $sql$UPDATE pvo_ops.session SET token_hash = decode('00', 'hex') WHERE owner_id = pg_temp.fixture_id(30)$sql$, '23514');
SELECT pg_temp.expect_constraint('invalid session expiration',
  $sql$UPDATE pvo_ops.session SET expires_at = issued_at WHERE owner_id = pg_temp.fixture_id(30)$sql$, '23514');
SELECT pg_temp.expect_constraint('blocked receipt retains verifier or outcome',
  $sql$UPDATE pvo_ops.operation_receipt SET blocked = true WHERE owner_id = pg_temp.fixture_id(30)$sql$, '23514');
SELECT pg_temp.expect_constraint('job completion exceeds total',
  $sql$UPDATE pvo_ops.operation_job SET completed_count = 2 WHERE id = pg_temp.fixture_id(31)$sql$, '23514');

ROLLBACK;
