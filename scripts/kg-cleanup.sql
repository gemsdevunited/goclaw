-- GoClaw Knowledge Graph Cleanup Script (DESTRUCTIVE)
-- IMPORTANT: Always take a backup BEFORE running this script:
--   docker exec goclaw-postgres-1 pg_dump -U goclaw -d goclaw > goclaw-backup-before-kg-cleanup.sql
--
-- Recommended dry-run check first:
--   docker exec -i goclaw-postgres-1 psql -U goclaw -d goclaw < scripts/kg-audit.sql
--
-- To apply cleanup:
--   docker exec -i goclaw-postgres-1 psql -U goclaw -d goclaw < scripts/kg-cleanup.sql

BEGIN;

-- 1. Delete operational cron-run noise, raw UUID nodes, ephemeral notes, and generic actor placeholders
DELETE FROM kg_entities
WHERE name ~* '^(Lượt|Luot|Curator Run|Round) [0-9]'
   OR name ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
   OR name ~* '(test note|pending note|daily-notes/)'
   OR external_id IN ('user', 'assistant', 'the-user', 'admin');

-- 2. Delete transactional SKU / Design ID codes extracted as product nodes
DELETE FROM kg_entities
WHERE entity_type = 'product'
  AND name ~ '^[A-Z]{2,6}[0-9]{2,}';

-- 3. Clear stale pending dedup candidates so remaining genuine entities can be re-scanned cleanly
DELETE FROM kg_dedup_candidates
WHERE status = 'pending';

COMMIT;
