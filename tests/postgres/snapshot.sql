-- Compare fixture rows. Upgrade checks omit the explicitly tested additions.
\if :{?full_snapshot}
\else
    \set full_snapshot false
\endif
SELECT format($query$
  SELECT %L, count(*), md5(coalesce(jsonb_agg(payload ORDER BY payload)::text, '[]'))
  FROM (SELECT to_jsonb(t) - %L AS payload FROM %I.%I t %s) AS rows_to_compare
$query$, tablename,
  CASE WHEN NOT :'full_snapshot'::boolean AND schemaname = 'pvo_ops' AND tablename = 'owner_account' THEN 'restore_epoch' ELSE '' END,
  schemaname, tablename,
  CASE WHEN NOT :'full_snapshot'::boolean AND schemaname = 'pvo' AND tablename = 'language' THEN $$WHERE code = 'en'$$ ELSE '' END)
FROM pg_tables WHERE schemaname = :'fixture_schema' ORDER BY tablename
\gexec
