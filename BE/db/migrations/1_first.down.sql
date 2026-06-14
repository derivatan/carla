DROP INDEX IF EXISTS idx_order_status;
DROP INDEX IF EXISTS idx_order_date;
DROP INDEX IF EXISTS idx_order_vehicle;

DROP TABLE IF EXISTS "order";
DROP TABLE IF EXISTS vehicle;

DROP TYPE IF EXISTS order_status;
