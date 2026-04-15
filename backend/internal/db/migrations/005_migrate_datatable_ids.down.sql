-- No rollback: reverting BIGSERIAL → UUID would lose auto-generated id values.
SELECT 1;
