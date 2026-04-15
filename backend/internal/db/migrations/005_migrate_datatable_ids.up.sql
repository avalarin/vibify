-- Migrate all datatable_* tables from UUID id to BIGSERIAL id.
-- Existing row data is preserved; only id values are regenerated as sequential integers.
DO $$
DECLARE
    tbl      TEXT;
    pk_name  TEXT;
BEGIN
    FOR tbl IN
        SELECT table_name
        FROM information_schema.tables
        WHERE table_schema = 'public'
          AND table_name LIKE 'datatable_%'
    LOOP
        -- Only process tables whose id column is still UUID type.
        IF EXISTS (
            SELECT 1 FROM information_schema.columns
            WHERE table_schema = 'public'
              AND table_name    = tbl
              AND column_name   = 'id'
              AND data_type     = 'uuid'
        ) THEN
            -- Find primary key constraint name.
            SELECT constraint_name INTO pk_name
            FROM information_schema.table_constraints
            WHERE table_schema   = 'public'
              AND table_name     = tbl
              AND constraint_type = 'PRIMARY KEY';

            -- Add new sequential id column (fills existing rows with 1, 2, 3 …).
            EXECUTE format('ALTER TABLE %I ADD COLUMN new_id BIGSERIAL', tbl);

            -- Drop old primary key and UUID id column.
            EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I', tbl, pk_name);
            EXECUTE format('ALTER TABLE %I DROP COLUMN id', tbl);

            -- Promote new_id to id and make it the primary key.
            EXECUTE format('ALTER TABLE %I RENAME COLUMN new_id TO id', tbl);
            EXECUTE format('ALTER TABLE %I ADD PRIMARY KEY (id)', tbl);

            RAISE NOTICE 'Migrated % id column from UUID to BIGSERIAL', tbl;
        END IF;
    END LOOP;
END $$;
