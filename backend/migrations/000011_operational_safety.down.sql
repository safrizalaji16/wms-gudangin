DROP INDEX IF EXISTS idx_stock_opname_items_product_id;
DROP INDEX IF EXISTS idx_stock_opnames_warehouse_id;
DROP INDEX IF EXISTS idx_stock_adjustment_items_product_id;
DROP INDEX IF EXISTS idx_stock_adjustments_warehouse_id;
DROP INDEX IF EXISTS idx_audit_logs_entity;
DROP INDEX IF EXISTS idx_audit_logs_user_id;
DROP INDEX IF EXISTS idx_users_role_id;

DROP TABLE IF EXISTS stock_opname_items;
DROP TABLE IF EXISTS stock_opnames;
DROP TABLE IF EXISTS stock_adjustment_items;
DROP TABLE IF EXISTS stock_adjustments;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS roles;
