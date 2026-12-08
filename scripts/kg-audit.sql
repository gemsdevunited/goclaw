-- Read-only health audit for GoClaw Knowledge Graph
-- Usage: docker exec -i goclaw-postgres-1 psql -U goclaw -d goclaw < scripts/kg-audit.sql

SELECT '1. PER-AGENT KG COUNTS' AS section;
SELECT a.agent_key,
       COUNT(e.id) AS entities,
       COUNT(e.id) FILTER (WHERE e.source_id IS NULL OR e.source_id = '') AS missing_source_id,
       (SELECT COUNT(*) FROM kg_relations r WHERE r.agent_id = a.id) AS relations,
       (SELECT COUNT(*) FROM kg_dedup_candidates d WHERE d.agent_id = a.id AND d.status = 'pending') AS pending_dedup
FROM agents a
LEFT JOIN kg_entities e ON e.agent_id = a.id
GROUP BY a.id, a.agent_key
ORDER BY entities DESC, a.agent_key;

SELECT '2. ENTITY TYPE SPREAD' AS section;
SELECT entity_type, COUNT(*) AS cnt
FROM kg_entities
GROUP BY entity_type
ORDER BY cnt DESC;

SELECT '3. RELATION TYPE SPREAD' AS section;
SELECT COUNT(DISTINCT relation_type) AS distinct_relation_types,
       COUNT(*) FILTER (WHERE relation_type = 'related_to') AS related_to_edges,
       COUNT(*) AS total_relations
FROM kg_relations;

SELECT '4. DETECTED NOISE COUNTS' AS section;
SELECT
  COUNT(*) FILTER (WHERE name ~* '^(Lượt|Luot|Curator Run|Round) [0-9]') AS cron_run_nodes,
  COUNT(*) FILTER (WHERE name ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') AS raw_uuid_nodes,
  COUNT(*) FILTER (WHERE name ~* '(test note|pending note|daily-notes/)') AS ephemeral_note_nodes,
  COUNT(*) FILTER (WHERE external_id IN ('user', 'assistant', 'the-user', 'admin')) AS generic_actor_nodes,
  COUNT(*) FILTER (WHERE entity_type = 'product' AND name ~ '^[A-Z]{2,6}[0-9]{2,}') AS sku_or_design_nodes
FROM kg_entities;
